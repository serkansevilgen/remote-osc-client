package client

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hypebeast/go-osc/osc"
)

func TestRegistrationResponseParsing(t *testing.T) {
	jsonStr := `{"id":5,"username":"bridge","network_name":"test-network"}`
	var reg RegistrationResponse
	err := json.Unmarshal([]byte(jsonStr), &reg)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}
	if reg.ID != 5 {
		t.Errorf("Expected ID 5, got %d", reg.ID)
	}
	if reg.Username != "bridge" {
		t.Errorf("Expected username 'bridge', got %s", reg.Username)
	}
	if reg.Network != "test-network" {
		t.Errorf("Expected network 'test-network', got %s", reg.Network)
	}
}

func TestConfigJSONParsing(t *testing.T) {
	jsonData := `{
		"serverAddress": "ws://127.0.0.1",
		"serverPort": 8081,
		"network": "test",
		"password": "test",
		"username": "bridge",
		"clientAddress": "0.0.0.0",
		"clientPort": 1337,
		"appAddress": "127.0.0.1",
		"appPort": 7770
	}`

	var cfg Config
	if err := json.Unmarshal([]byte(jsonData), &cfg); err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	if cfg.ServerAddress != "ws://127.0.0.1" {
		t.Errorf("Expected serverAddress 'ws://127.0.0.1', got %s", cfg.ServerAddress)
	}
	if cfg.ServerPort != 8081 {
		t.Errorf("Expected serverPort 8081, got %d", cfg.ServerPort)
	}
	if cfg.AppPort != 7770 {
		t.Errorf("Expected appPort 7770, got %d", cfg.AppPort)
	}
	if cfg.ClientPort != 1337 {
		t.Errorf("Expected clientPort 1337, got %d", cfg.ClientPort)
	}
}

func TestServerURLParsing(t *testing.T) {
	tests := []struct {
		serverAddress string
		serverPort    int
		network       string
		username      string
		token         string
		expectedWSURL string
		expectedReg   string
	}{
		{"ws://127.0.0.1", 8081, "test", "bridge", "abc123", "ws://127.0.0.1:8081?network=test&username=bridge&token=abc123", "http://127.0.0.1:8081/register"},
		{"wss://example.com", 443, "mynetwork", "user1", "xyz789", "wss://example.com:443?network=mynetwork&username=user1&token=xyz789", "https://example.com:443/register"},
		{"127.0.0.1", 8081, "network_test", "bridge", "tok", "ws://127.0.0.1:8081?network=network_test&username=bridge&token=tok", "http://127.0.0.1:8081/register"},
		{"https://example.com", 443, "cloud net", "bridge", "t", "wss://example.com:443?network=cloud+net&username=bridge&token=t", "https://example.com:443/register"},
	}

	for _, tt := range tests {
		if actual := buildWebSocketURL(tt.serverAddress, tt.serverPort, tt.network, tt.username, tt.token); actual != tt.expectedWSURL {
			t.Errorf("buildWebSocketURL(%q, %d, %q, %q, %q) = %q, want %q", tt.serverAddress, tt.serverPort, tt.network, tt.username, tt.token, actual, tt.expectedWSURL)
		}
		if actual := buildRegisterURL(tt.serverAddress, tt.serverPort); actual != tt.expectedReg {
			t.Errorf("buildRegisterURL(%q, %d) = %q, want %q", tt.serverAddress, tt.serverPort, actual, tt.expectedReg)
		}
	}
}

func TestRegistrationHTTPEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/register" {
			t.Errorf("Expected path /register, got %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id":0,"username":"bridge","network_name":"test"}`)); err != nil {
			t.Errorf("Failed to write response: %v", err)
		}
	}))
	defer server.Close()

	host, portStr, err := net.SplitHostPort(server.URL[len("http://"):])
	if err != nil {
		t.Fatalf("Failed to parse test server URL: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("Failed to parse port: %v", err)
	}

	client := &OSCClient{
		cfg: &Config{
			ServerAddress: "http://" + host,
			ServerPort:    port,
			Network:       "test",
			Password:      "test",
			Username:      "bridge",
		},
		reconnectDelay: 0,
		stopCh:         make(chan struct{}),
	}

	reg, err := client.register()
	if err != nil {
		t.Fatalf("register() failed: %v", err)
	}
	if reg.ID != 0 {
		t.Errorf("Expected ID 0, got %d", reg.ID)
	}
	if reg.Username != "bridge" {
		t.Errorf("Expected username 'bridge', got %s", reg.Username)
	}
	if reg.Network != "test" {
		t.Errorf("Expected network 'test', got %s", reg.Network)
	}
}

func TestRegistrationErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := w.Write([]byte(`{"error":"invalid password"}`)); err != nil {
			t.Errorf("Failed to write response: %v", err)
		}
	}))
	defer server.Close()

	host, portStr, err := net.SplitHostPort(server.URL[len("http://"):])
	if err != nil {
		t.Fatalf("Failed to parse test server URL: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("Failed to parse port: %v", err)
	}

	client := &OSCClient{
		cfg: &Config{
			ServerAddress: "http://" + host,
			ServerPort:    port,
			Network:       "test",
			Password:      "wrong",
			Username:      "bridge",
		},
		reconnectDelay: 0,
		stopCh:         make(chan struct{}),
	}

	_, err = client.register()
	if err == nil {
		t.Fatal("Expected error for unauthorized registration, got nil")
	}
}

func TestTextFrameToOSC(t *testing.T) {
	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to resolve UDP: %v", err)
	}
	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		t.Fatalf("Failed to listen UDP: %v", err)
	}
	defer udpConn.Close()

	localAddr := udpConn.LocalAddr().(*net.UDPAddr)
	client := NewOSCClient(&Config{
		ServerAddress: "ws://127.0.0.1",
		ServerPort:    8081,
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
		ClientAddress: "0.0.0.0",
		ClientPort:    0,
		AppAddress:    localAddr.IP.String(),
		AppPort:       localAddr.Port,
	})

	if err := client.connectUDP(); err != nil {
		t.Fatalf("connectUDP failed: %v", err)
	}

	jsonData := []byte(`{"type":"code","network":"test","payload":"hello world"}`)
	client.handleTextMessage(jsonData)

	buf := make([]byte, 65535)
	udpConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, _, err := udpConn.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("Failed to read UDP: %v", err)
	}

	packet, err := osc.ParsePacket(string(buf[:n]))
	if err != nil {
		t.Fatalf("Failed to parse OSC packet: %v", err)
	}

	msg, ok := packet.(*osc.Message)
	if !ok {
		t.Fatalf("Expected *osc.Message, got %T", packet)
	}

	if msg.Address != "/code/test" {
		t.Errorf("Expected address /code/test, got %s", msg.Address)
	}
	if len(msg.Arguments) != 1 {
		t.Fatalf("Expected 1 argument, got %d", len(msg.Arguments))
	}
	payload, ok := msg.Arguments[0].(string)
	if !ok {
		t.Fatalf("Expected string argument, got %T", msg.Arguments[0])
	}
	if payload != "hello world" {
		t.Errorf("Expected payload 'hello world', got %s", payload)
	}
}

func TestOSCToTextFrame(t *testing.T) {
	var receivedText []byte
	var mu sync.Mutex

	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("Upgrade failed: %v", err)
			return
		}
		defer conn.Close()

		for {
			msgType, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			mu.Lock()
			receivedText = make([]byte, len(data))
			copy(receivedText, data)
			mu.Unlock()
			_ = msgType
		}
	}))
	defer server.Close()

	host, portStr, err := net.SplitHostPort(server.URL[len("http://"):])
	if err != nil {
		t.Fatalf("Failed to parse server URL: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("Failed to parse port: %v", err)
	}

	client := NewOSCClient(&Config{
		ServerAddress: "http://" + host,
		ServerPort:    port,
		Network:       "test",
		Password:      "test",
		Username:      "bridge",
	})

	wsURL := fmt.Sprintf("ws://%s:%d?network=test&username=bridge&token=dummy", host, port)
	wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to dial test server: %v", err)
	}
	defer wsConn.Close()

	client.setWebSocket(wsConn)

	msg := osc.NewMessage("/code/test", "schedule i1, 0, 1, 35")
	client.forwardToWebSocket(msg)

	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	data := make([]byte, len(receivedText))
	copy(data, receivedText)
	mu.Unlock()

	if len(data) == 0 {
		t.Fatal("No text message received on server")
	}

	var wsMsg WSMessage
	if err := json.Unmarshal(data, &wsMsg); err != nil {
		t.Fatalf("Failed to unmarshal received text message: %v", err)
	}

	if wsMsg.Type != "code" {
		t.Errorf("Expected type 'code', got %s", wsMsg.Type)
	}
	if wsMsg.Network != "test" {
		t.Errorf("Expected network 'test', got %s", wsMsg.Network)
	}
	if wsMsg.Payload != "schedule i1, 0, 1, 35" {
		t.Errorf("Expected payload 'schedule i1, 0, 1, 35', got %s", wsMsg.Payload)
	}
	if wsMsg.Sender != "bridge" {
		t.Errorf("Expected sender 'bridge', got %s", wsMsg.Sender)
	}
}

func TestHandleTextMessageInvalidJSON(t *testing.T) {
	client := NewOSCClient(&Config{
		Network: "test",
	})
	// Should not panic on invalid JSON
	client.handleTextMessage([]byte("not json"))
}

func TestHandleTextMessageWrongNetwork(t *testing.T) {
	client := NewOSCClient(&Config{
		Network: "test",
	})
	// Should not send UDP for wrong network
	client.handleTextMessage([]byte(`{"type":"code","network":"other","payload":"x"}`))
}

func TestForwardToWebSocketDropsUnknownAddress(t *testing.T) {
	client := NewOSCClient(&Config{
		Network: "test",
	})
	// Should not panic when wsConn is nil
	client.forwardToWebSocket(osc.NewMessage("/unknown", "data"))
}

// Regression test: ensures Sender is populated in outgoing WS text frames.
// Prior to the fix, WSMessage.Sender was left empty, causing the server
// to receive "sender":"" and other clients to not know who sent the message.
func TestForwardToWebSocketPopulatesSender(t *testing.T) {
	var receivedText []byte
	var mu sync.Mutex

	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("Upgrade failed: %v", err)
			return
		}
		defer conn.Close()

		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			mu.Lock()
			receivedText = make([]byte, len(data))
			copy(receivedText, data)
			mu.Unlock()
		}
	}))
	defer server.Close()

	host, portStr, err := net.SplitHostPort(server.URL[len("http://"):])
	if err != nil {
		t.Fatalf("Failed to parse server URL: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("Failed to parse port: %v", err)
	}

	client := NewOSCClient(&Config{
		ServerAddress: "http://" + host,
		ServerPort:    port,
		Network:       "test",
		Password:      "test",
		Username:      "alice",
	})

	wsURL := fmt.Sprintf("ws://%s:%d?network=test&username=alice&token=dummy", host, port)
	wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to dial test server: %v", err)
	}
	defer wsConn.Close()

	client.setWebSocket(wsConn)

	// Send a code message — this must include the sender
	msg := osc.NewMessage("/code/test", "print(1)")
	client.forwardToWebSocket(msg)

	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	data := make([]byte, len(receivedText))
	copy(data, receivedText)
	mu.Unlock()

	if len(data) == 0 {
		t.Fatal("No text message received on server")
	}

	var wsMsg WSMessage
	if err := json.Unmarshal(data, &wsMsg); err != nil {
		t.Fatalf("Failed to unmarshal received text message: %v", err)
	}

	if wsMsg.Sender == "" {
		t.Errorf("Sender field is empty — expected 'alice'")
	}
	if wsMsg.Sender != "alice" {
		t.Errorf("Expected sender 'alice', got %q", wsMsg.Sender)
	}
}
