package client

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hypebeast/go-osc/osc"
)

// ---------------------------------------------------------------------------
// Mock Server
// ---------------------------------------------------------------------------

type mockServer struct {
	t        *testing.T
	server   *httptest.Server
	upgrader websocket.Upgrader

	mu       sync.Mutex
	rooms    map[string]map[*websocket.Conn]bool
	received [][]byte
	recvType []int
	regCount int
}

func newMockServer(t *testing.T) *mockServer {
	m := &mockServer{
		t:     t,
		rooms: make(map[string]map[*websocket.Conn]bool),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/register", m.handleRegister)
	mux.HandleFunc("/", m.handleWS)
	m.server = httptest.NewServer(mux)
	return m
}

func (m *mockServer) stop() {
	m.mu.Lock()
	for _, room := range m.rooms {
		for conn := range room {
			conn.Close()
		}
	}
	m.mu.Unlock()
	m.server.Close()
}

func (m *mockServer) httpURL() string {
	return m.server.URL
}

func (m *mockServer) port() int {
	hostPort := strings.TrimPrefix(m.server.URL, "http://")
	_, portStr, err := net.SplitHostPort(hostPort)
	if err != nil {
		m.t.Fatalf("bad server URL: %v", err)
	}
	p, _ := strconv.Atoi(portStr)
	return p
}

func (m *mockServer) host() string {
	hostPort := strings.TrimPrefix(m.server.URL, "http://")
	host, _, _ := net.SplitHostPort(hostPort)
	return host
}

func (m *mockServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Username    string `json:"username"`
		NetworkName string `json:"network_name"`
		Password    string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	m.mu.Lock()
	m.regCount++
	m.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	resp := RegistrationResponse{
		ID:           0,
		Username:     req.Username,
		Network:      req.NetworkName,
		SessionToken: fmt.Sprintf("tok-%d", time.Now().UnixNano()),
	}
	json.NewEncoder(w).Encode(resp)
}

func (m *mockServer) handleWS(w http.ResponseWriter, r *http.Request) {
	if !websocket.IsWebSocketUpgrade(r) {
		http.Error(w, "not a websocket request", http.StatusBadRequest)
		return
	}
	q := r.URL.Query()
	network := q.Get("network")
	username := q.Get("username")
	token := q.Get("token")
	if network == "" || username == "" || token == "" {
		http.Error(w, "missing params", http.StatusBadRequest)
		return
	}

	conn, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	if err != nil {
		m.t.Logf("upgrade error: %v", err)
		return
	}

	m.mu.Lock()
	if m.rooms[network] == nil {
		m.rooms[network] = make(map[*websocket.Conn]bool)
	}
	m.rooms[network][conn] = true
	m.mu.Unlock()

	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		m.mu.Lock()
		m.received = append(m.received, append([]byte(nil), data...))
		m.recvType = append(m.recvType, msgType)
		// broadcast to room (echo)
		for peer := range m.rooms[network] {
			if peer != conn {
				peer.WriteMessage(msgType, data)
			}
		}
		m.mu.Unlock()
	}

	m.mu.Lock()
	if m.rooms[network] != nil {
		delete(m.rooms[network], conn)
		if len(m.rooms[network]) == 0 {
			delete(m.rooms, network)
		}
	}
	m.mu.Unlock()
	conn.Close()
}

func (m *mockServer) broadcast(network string, msgType int, data []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for conn := range m.rooms[network] {
		conn.WriteMessage(msgType, data)
	}
}

func (m *mockServer) closeAll(network string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for conn := range m.rooms[network] {
		conn.Close()
	}
	m.rooms[network] = nil
}

func (m *mockServer) receivedMessages() ([][]byte, []int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([][]byte, len(m.received))
	for i, b := range m.received {
		cp[i] = append([]byte(nil), b...)
	}
	ctp := make([]int, len(m.recvType))
	copy(ctp, m.recvType)
	return cp, ctp
}

func (m *mockServer) regCountValue() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.regCount
}

// ---------------------------------------------------------------------------
// UDP App Listener (simulates Csound / SC / PD)
// ---------------------------------------------------------------------------

type udpAppListener struct {
	conn     *net.UDPConn
	messages []*osc.Message
	mu       sync.Mutex
}

func newUDPAppListener(t *testing.T) *udpAppListener {
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("resolve UDP: %v", err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		t.Fatalf("listen UDP: %v", err)
	}
	u := &udpAppListener{conn: conn}
	go u.serve()
	return u
}

func (u *udpAppListener) serve() {
	buf := make([]byte, 65535)
	for {
		n, _, err := u.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		packet, err := osc.ParsePacket(string(buf[:n]))
		if err != nil {
			continue
		}
		switch p := packet.(type) {
		case *osc.Message:
			u.mu.Lock()
			u.messages = append(u.messages, p)
			u.mu.Unlock()
		case *osc.Bundle:
			u.mu.Lock()
			for _, m := range p.Messages {
				u.messages = append(u.messages, m)
			}
			u.mu.Unlock()
		}
	}
}

func (u *udpAppListener) stop() {
	u.conn.Close()
}

func (u *udpAppListener) port() int {
	return u.conn.LocalAddr().(*net.UDPAddr).Port
}

func (u *udpAppListener) popMessages() []*osc.Message {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := u.messages
	u.messages = nil
	return out
}

func (u *udpAppListener) waitForMessages(t *testing.T, count int, timeout time.Duration) []*osc.Message {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		msgs := u.popMessages()
		if len(msgs) >= count {
			return msgs
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %d UDP messages", count)
	return nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func findFreeUDPPort(t *testing.T) int {
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	l, err := net.ListenUDP("udp", addr)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := l.LocalAddr().(*net.UDPAddr).Port
	l.Close()
	return port
}

func sendUDP(addr string, msg *osc.Message) error {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	data, err := msg.MarshalBinary()
	if err != nil {
		return err
	}
	_, err = conn.Write(data)
	return err
}

// ---------------------------------------------------------------------------
// Integration Tests
// ---------------------------------------------------------------------------

func TestIntegration_BinaryRelay(t *testing.T) {
	mock := newMockServer(t)
	defer mock.stop()

	app := newUDPAppListener(t)
	defer app.stop()

	clientPort := findFreeUDPPort(t)
	cfg := &Config{
		ServerAddress: "http://" + mock.host(),
		ServerPort:    mock.port(),
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "127.0.0.1",
		ClientPort:    clientPort,
		AppAddress:    "127.0.0.1",
		AppPort:       app.port(),
	}
	c := NewOSCClient(cfg)
	c.reconnectDelay = 50 * time.Millisecond
	go c.Start()
	defer c.Stop()

	// wait for client to connect
	time.Sleep(300 * time.Millisecond)

	// server sends binary OSC to client
	msg := osc.NewMessage("/test", int32(0), "kvol", float32(0.5), "alice", "test")
	data, _ := msg.MarshalBinary()
	mock.broadcast("test", websocket.BinaryMessage, data)

	msgs := app.waitForMessages(t, 1, 2*time.Second)
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}
	if msgs[0].Address != "/test" {
		t.Errorf("expected address /test, got %s", msgs[0].Address)
	}
	if len(msgs[0].Arguments) != 5 {
		t.Errorf("expected 5 args, got %d", len(msgs[0].Arguments))
	}
}

func TestIntegration_TextCodeRelay(t *testing.T) {
	mock := newMockServer(t)
	defer mock.stop()

	app := newUDPAppListener(t)
	defer app.stop()

	clientPort := findFreeUDPPort(t)
	cfg := &Config{
		ServerAddress: "http://" + mock.host(),
		ServerPort:    mock.port(),
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "127.0.0.1",
		ClientPort:    clientPort,
		AppAddress:    "127.0.0.1",
		AppPort:       app.port(),
	}
	c := NewOSCClient(cfg)
	c.reconnectDelay = 50 * time.Millisecond
	go c.Start()
	defer c.Stop()

	time.Sleep(300 * time.Millisecond)

	wsMsg := WSMessage{Type: "code", Network: "test", Payload: "print(1)", Sender: "alice"}
	data, _ := json.Marshal(wsMsg)
	mock.broadcast("test", websocket.TextMessage, data)

	msgs := app.waitForMessages(t, 1, 2*time.Second)
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}
	if msgs[0].Address != "/code/test" {
		t.Errorf("expected address /code/test, got %s", msgs[0].Address)
	}
	if len(msgs[0].Arguments) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(msgs[0].Arguments))
	}
	payload, ok := msgs[0].Arguments[0].(string)
	if !ok || payload != "print(1)" {
		t.Errorf("expected payload 'print(1)', got %v", msgs[0].Arguments[0])
	}
}

func TestIntegration_TextTextRelay(t *testing.T) {
	mock := newMockServer(t)
	defer mock.stop()

	app := newUDPAppListener(t)
	defer app.stop()

	clientPort := findFreeUDPPort(t)
	cfg := &Config{
		ServerAddress: "http://" + mock.host(),
		ServerPort:    mock.port(),
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "127.0.0.1",
		ClientPort:    clientPort,
		AppAddress:    "127.0.0.1",
		AppPort:       app.port(),
	}
	c := NewOSCClient(cfg)
	c.reconnectDelay = 50 * time.Millisecond
	go c.Start()
	defer c.Stop()

	time.Sleep(300 * time.Millisecond)

	wsMsg := WSMessage{Type: "text", Network: "test", Payload: "hello", Sender: "alice"}
	data, _ := json.Marshal(wsMsg)
	mock.broadcast("test", websocket.TextMessage, data)

	msgs := app.waitForMessages(t, 1, 2*time.Second)
	if len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(msgs))
	}
	if msgs[0].Address != "/text/test" {
		t.Errorf("expected address /text/test, got %s", msgs[0].Address)
	}
	payload, _ := msgs[0].Arguments[0].(string)
	if payload != "hello" {
		t.Errorf("expected payload 'hello', got %s", payload)
	}
}

func TestIntegration_UDPSendBinary(t *testing.T) {
	mock := newMockServer(t)
	defer mock.stop()

	app := newUDPAppListener(t)
	defer app.stop()

	clientPort := findFreeUDPPort(t)
	cfg := &Config{
		ServerAddress: "http://" + mock.host(),
		ServerPort:    mock.port(),
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "127.0.0.1",
		ClientPort:    clientPort,
		AppAddress:    "127.0.0.1",
		AppPort:       app.port(),
	}
	c := NewOSCClient(cfg)
	c.reconnectDelay = 50 * time.Millisecond
	go c.Start()
	defer c.Stop()

	time.Sleep(300 * time.Millisecond)

	// local app sends OSC to client's UDP listener
	msg := osc.NewMessage("/data", "freq", float32(440.0))
	clientUDPAddr := fmt.Sprintf("127.0.0.1:%d", clientPort)
	if err := sendUDP(clientUDPAddr, msg); err != nil {
		t.Fatalf("send UDP failed: %v", err)
	}

	// wait for server to receive the WS frame
	var received [][]byte
	var types []int
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		received, types = mock.receivedMessages()
		if len(received) >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(received) == 0 {
		t.Fatal("timeout waiting for server to receive WS message")
	}
	if types[0] != websocket.BinaryMessage {
		t.Errorf("expected binary message, got type %d", types[0])
	}

	// verify the bytes round-trip as the same OSC message
	pkt, err := osc.ParsePacket(string(received[0]))
	if err != nil {
		t.Fatalf("failed to parse received OSC: %v", err)
	}
	m, ok := pkt.(*osc.Message)
	if !ok {
		t.Fatalf("expected *osc.Message, got %T", pkt)
	}
	if m.Address != "/test" {
		t.Errorf("expected address /test, got %s", m.Address)
	}
	if len(m.Arguments) != 5 {
		t.Fatalf("expected 5 args, got %d", len(m.Arguments))
	}
	if m.Arguments[1] != "freq" {
		t.Errorf("expected param freq, got %v", m.Arguments[1])
	}
	if m.Arguments[3] != "bridge" {
		t.Errorf("expected username bridge injected by client, got %v", m.Arguments[3])
	}
	if m.Arguments[4] != "test" {
		t.Errorf("expected network test injected by client, got %v", m.Arguments[4])
	}
}

func TestIntegration_UDPSendCode(t *testing.T) {
	mock := newMockServer(t)
	defer mock.stop()

	app := newUDPAppListener(t)
	defer app.stop()

	clientPort := findFreeUDPPort(t)
	cfg := &Config{
		ServerAddress: "http://" + mock.host(),
		ServerPort:    mock.port(),
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "127.0.0.1",
		ClientPort:    clientPort,
		AppAddress:    "127.0.0.1",
		AppPort:       app.port(),
	}
	c := NewOSCClient(cfg)
	c.reconnectDelay = 50 * time.Millisecond
	go c.Start()
	defer c.Stop()

	time.Sleep(300 * time.Millisecond)

	msg := osc.NewMessage("/code/test", "schedule i1")
	clientUDPAddr := fmt.Sprintf("127.0.0.1:%d", clientPort)
	if err := sendUDP(clientUDPAddr, msg); err != nil {
		t.Fatalf("send UDP failed: %v", err)
	}

	var received [][]byte
	var types []int
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		received, types = mock.receivedMessages()
		if len(received) >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(received) == 0 {
		t.Fatal("timeout waiting for server to receive WS message")
	}
	if types[0] != websocket.TextMessage {
		t.Errorf("expected text message, got type %d", types[0])
	}

	var wsMsg WSMessage
	if err := json.Unmarshal(received[0], &wsMsg); err != nil {
		t.Fatalf("failed to unmarshal received text: %v", err)
	}
	if wsMsg.Type != "code" {
		t.Errorf("expected type 'code', got %s", wsMsg.Type)
	}
	if wsMsg.Sender != "bridge" {
		t.Errorf("expected sender 'bridge', got %s", wsMsg.Sender)
	}
	if wsMsg.Payload != "schedule i1" {
		t.Errorf("expected payload 'schedule i1', got %s", wsMsg.Payload)
	}
}

func TestIntegration_Reconnect(t *testing.T) {
	mock := newMockServer(t)
	defer mock.stop()

	app := newUDPAppListener(t)
	defer app.stop()

	clientPort := findFreeUDPPort(t)
	cfg := &Config{
		ServerAddress: "http://" + mock.host(),
		ServerPort:    mock.port(),
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "127.0.0.1",
		ClientPort:    clientPort,
		AppAddress:    "127.0.0.1",
		AppPort:       app.port(),
	}
	c := NewOSCClient(cfg)
	c.reconnectDelay = 50 * time.Millisecond
	go c.Start()
	defer c.Stop()

	time.Sleep(300 * time.Millisecond)
	if mock.regCountValue() < 1 {
		t.Fatal("client did not register")
	}

	// force close all WS connections
	mock.closeAll("test")

	// wait for reconnect
	time.Sleep(400 * time.Millisecond)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if mock.regCountValue() >= 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if mock.regCountValue() < 2 {
		t.Fatalf("client did not re-register after disconnect (count=%d)", mock.regCountValue())
	}
}

func TestIntegration_GracefulStop(t *testing.T) {
	mock := newMockServer(t)
	defer mock.stop()

	app := newUDPAppListener(t)
	defer app.stop()

	clientPort := findFreeUDPPort(t)
	cfg := &Config{
		ServerAddress: "http://" + mock.host(),
		ServerPort:    mock.port(),
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "127.0.0.1",
		ClientPort:    clientPort,
		AppAddress:    "127.0.0.1",
		AppPort:       app.port(),
	}
	c := NewOSCClient(cfg)
	c.reconnectDelay = 50 * time.Millisecond
	go c.Start()

	time.Sleep(300 * time.Millisecond)

	// stop should not panic even if called multiple times
	c.Stop()
	c.Stop()

	// give goroutines time to exit
	time.Sleep(100 * time.Millisecond)
}
