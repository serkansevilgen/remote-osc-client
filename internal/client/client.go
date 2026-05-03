package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gorilla/websocket"
	"github.com/hypebeast/go-osc/osc"
)

type Config struct {
	ServerAddress string
	ServerPort    int
	Network       string
	Password      string
	Username      string
	ClientAddress string
	ClientPort    int
	AppAddress    string
	AppPort       int
}

type RegistrationResponse struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	Network      string `json:"network_name"`
	SessionToken string `json:"session_token"`
}

type WSMessage struct {
	Type    string `json:"type"`
	Network string `json:"network"`
	Payload string `json:"payload"`
	Sender  string `json:"sender"`
}

type OSCClient struct {
	cfg            *Config
	wsConn         *websocket.Conn
	wsMu           sync.Mutex
	writeMu        sync.Mutex
	userID         int
	userIDMu       sync.RWMutex
	udpConn        *osc.Client
	udpServer      *osc.Server
	sessionToken   string
	reconnectDelay time.Duration
	stopCh         chan struct{}
	stopOnce       sync.Once
}

const (
	pongWait   = 60 * time.Second
	pingPeriod = 25 * time.Second
)

func NewOSCClient(cfg *Config) *OSCClient {
	return &OSCClient{
		cfg:            cfg,
		reconnectDelay: time.Second,
		stopCh:         make(chan struct{}),
	}
}

func (c *OSCClient) Start() error {
	if err := c.connectUDP(); err != nil {
		return fmt.Errorf("UDP connection failed: %w", err)
	}

	if err := c.startUDPListener(); err != nil {
		return fmt.Errorf("UDP listener failed: %w", err)
	}

	c.connectWebSocket()
	return nil
}

func (c *OSCClient) Stop() {
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
	c.closeWebSocket()
	c.closeUDPListener()
}

func (c *OSCClient) register() (*RegistrationResponse, error) {
	registerURL := buildRegisterURL(c.cfg.ServerAddress, c.cfg.ServerPort)

	payload := map[string]string{
		"username":     c.cfg.Username,
		"network_name": c.cfg.Network,
		"password":     c.cfg.Password,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", registerURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("registration failed with status %d (failed to read response body: %w)", resp.StatusCode, readErr)
		}
		return nil, fmt.Errorf("registration failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var reg RegistrationResponse
	if err := json.NewDecoder(resp.Body).Decode(&reg); err != nil {
		return nil, err
	}

	return &reg, nil
}

func (c *OSCClient) connectUDP() error {
	c.udpConn = osc.NewClient(c.cfg.AppAddress, c.cfg.AppPort)
	log.Printf("UDP OSC client ready (sending to %s:%d)", c.cfg.AppAddress, c.cfg.AppPort)
	return nil
}

func (c *OSCClient) startUDPListener() error {
	if c.cfg.ClientPort == 0 {
		log.Println("UDP listener disabled (clientPort not set)")
		return nil
	}

	addr := fmt.Sprintf("%s:%d", c.cfg.ClientAddress, c.cfg.ClientPort)
	dispatcher := osc.NewStandardDispatcher()
	dispatcher.AddMsgHandler("/data", func(msg *osc.Message) {
		c.forwardToWebSocket(msg)
	})
	dispatcher.AddMsgHandler("/code", func(msg *osc.Message) {
		c.forwardToWebSocket(msg)
	})
	dispatcher.AddMsgHandler("/text", func(msg *osc.Message) {
		c.forwardToWebSocket(msg)
	})
	dispatcher.AddMsgHandler("/"+c.cfg.Network, func(msg *osc.Message) {
		c.forwardToWebSocket(msg)
	})
	dispatcher.AddMsgHandler("/code/"+c.cfg.Network, func(msg *osc.Message) {
		c.forwardToWebSocket(msg)
	})
	dispatcher.AddMsgHandler("/text/"+c.cfg.Network, func(msg *osc.Message) {
		c.forwardToWebSocket(msg)
	})

	c.udpServer = &osc.Server{
		Addr:       addr,
		Dispatcher: dispatcher,
	}

	go func() {
		if err := c.udpServer.ListenAndServe(); err != nil {
			select {
			case <-c.stopCh:
				return
			default:
				log.Printf("UDP listener error: %v", err)
			}
		}
	}()

	log.Printf("UDP OSC listener ready on %s", addr)
	return nil
}

func (c *OSCClient) connectWebSocket() {
	for {
		select {
		case <-c.stopCh:
			return
		default:
		}

		reg, err := c.register()
		if err != nil {
			log.Printf("Registration error: %v", err)
			time.Sleep(c.reconnectDelay)
			c.reconnectDelay = min(c.reconnectDelay*2, 30*time.Second)
			continue
		}
		c.sessionToken = reg.SessionToken
		c.setUserID(reg.ID)
		log.Printf("Registered as \"%s\" id=%d in network \"%s\"", reg.Username, reg.ID, reg.Network)

		wsURL := buildWebSocketURL(c.cfg.ServerAddress, c.cfg.ServerPort, c.cfg.Network, c.cfg.Username, c.sessionToken)
		log.Printf("Connecting to %s ...", wsURL)

		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			log.Printf("WebSocket dial error: %v", err)
			time.Sleep(c.reconnectDelay)
			c.reconnectDelay = min(c.reconnectDelay*2, 30*time.Second)
			continue
		}

		c.setWebSocket(conn)
		log.Printf("Connected — network: %s, forwarding /%s → UDP %s:%d",
			c.cfg.Network, c.cfg.Network, c.cfg.AppAddress, c.cfg.AppPort)
		c.reconnectDelay = time.Second

		c.readLoop(conn)
		log.Printf("WS closed. Reconnecting in %v...", c.reconnectDelay)
		time.Sleep(c.reconnectDelay)
		c.reconnectDelay = min(c.reconnectDelay*2, 30*time.Second)
	}
}

func (c *OSCClient) readLoop(conn *websocket.Conn) {
	defer func() {
		conn.Close()
		c.clearWebSocket(conn)
	}()

	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	done := make(chan struct{})
	defer close(done)
	go c.pingLoop(conn, done)

	for {
		select {
		case <-c.stopCh:
			return
		default:
		}

		msgType, data, err := conn.ReadMessage()
		if err != nil {
			select {
			case <-c.stopCh:
				return
			default:
			}
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WS error: %v", err)
			}
			return
		}

		if msgType == websocket.TextMessage {
			c.handleTextMessage(data)
		} else if isJSONFrame(data) {
			c.handleTextMessage(data)
		} else {
			c.handleMessage(data)
		}
	}
}

func (c *OSCClient) pingLoop(conn *websocket.Conn, done <-chan struct{}) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-c.stopCh:
			return
		case <-ticker.C:
			if err := c.writeWebSocketControl(conn, websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second)); err != nil {
				return
			}
		}
	}
}

func (c *OSCClient) handleMessage(data []byte) {
	packet, err := osc.ParsePacket(string(data))
	if err != nil {
		log.Printf("Failed to parse OSC message: %v", err)
		return
	}

	c.processPacket(packet)
}

func isJSONFrame(data []byte) bool {
	for _, b := range data {
		if unicode.IsSpace(rune(b)) {
			continue
		}
		return b == '{'
	}
	return false
}

func (c *OSCClient) handleTextMessage(data []byte) {
	var wsMsg WSMessage
	if err := json.Unmarshal(data, &wsMsg); err != nil {
		log.Printf("Failed to parse WS text message: %v", err)
		return
	}
	if wsMsg.Network != c.cfg.Network {
		log.Printf("WS text message for wrong network: %s", wsMsg.Network)
		return
	}

	var oscAddr string
	switch wsMsg.Type {
	case "code":
		oscAddr = "/code/" + c.cfg.Network
	case "text":
		oscAddr = "/text/" + c.cfg.Network
	default:
		log.Printf("Unknown WS text message type: %s", wsMsg.Type)
		return
	}

	oscMsg := osc.NewMessage(oscAddr, wsMsg.Payload)
	log.Printf("WS → UDP %s [%s]", oscMsg.Address, wsMsg.Payload)

	if c.udpConn != nil {
		if err := c.udpConn.Send(oscMsg); err != nil {
			log.Printf("Failed to send UDP: %v", err)
		}
	}
}

func (c *OSCClient) processPacket(packet osc.Packet) {
	switch p := packet.(type) {
	case *osc.Message:
		c.forwardMessage(p)
	case *osc.Bundle:
		for _, msg := range p.Messages {
			c.forwardMessage(msg)
		}
		for _, nested := range p.Bundles {
			c.processPacket(nested)
		}
	}
}

func (c *OSCClient) forwardMessage(msg *osc.Message) {
	oscAddress := fmt.Sprintf("/%s", c.cfg.Network)
	if msg.Address != oscAddress {
		return
	}

	log.Printf("OSC → %s %v", msg.Address, msg.Arguments)

	if c.udpConn != nil {
		if err := c.udpConn.Send(msg); err != nil {
			log.Printf("Failed to send UDP: %v", err)
		}
	}
}

func (c *OSCClient) forwardToWebSocket(msg *osc.Message) {
	c.wsMu.Lock()
	conn := c.wsConn
	c.wsMu.Unlock()

	if conn == nil {
		log.Printf("WS not connected, dropping OSC message")
		return
	}

	oscAddress := msg.Address
	dataAddr := "/data"
	networkAddr := "/" + c.cfg.Network
	codeLocalAddr := "/code"
	codeAddr := "/code/" + c.cfg.Network
	textLocalAddr := "/text"
	textAddr := "/text/" + c.cfg.Network

	switch {
	case oscAddress == dataAddr || oscAddress == networkAddr:
		normalized, err := c.normalizeLocalDataMessage(msg)
		if err != nil {
			log.Printf("Dropping %s: %v", oscAddress, err)
			return
		}
		data, err := normalized.MarshalBinary()
		if err != nil {
			log.Printf("Failed to marshal OSC message: %v", err)
			return
		}
		if err := c.writeWebSocketMessage(conn, websocket.BinaryMessage, data); err != nil {
			log.Printf("Failed to send OSC over WS: %v", err)
			return
		}
		log.Printf("UDP → WS %s %v", normalized.Address, normalized.Arguments)

	case oscAddress == codeLocalAddr || oscAddress == textLocalAddr || oscAddress == codeAddr || oscAddress == textAddr:
		if len(msg.Arguments) == 0 {
			log.Printf("Dropping %s: no payload argument", oscAddress)
			return
		}
		payload, ok := msg.Arguments[0].(string)
		if !ok {
			log.Printf("Dropping %s: first argument is not a string", oscAddress)
			return
		}
		msgType := "text"
		if oscAddress == codeAddr || oscAddress == codeLocalAddr {
			msgType = "code"
		}
		wsMsg := WSMessage{
			Type:    msgType,
			Network: c.cfg.Network,
			Payload: payload,
			Sender:  c.cfg.Username,
		}
		data, err := json.Marshal(wsMsg)
		if err != nil {
			log.Printf("Failed to marshal WS text message: %v", err)
			return
		}
		if err := c.writeWebSocketMessage(conn, websocket.TextMessage, data); err != nil {
			log.Printf("Failed to send text over WS: %v", err)
			return
		}
		log.Printf("UDP → WS %s [%s]", oscAddress, payload)

	default:
		log.Printf("Dropping OSC message with unexpected address: %s", oscAddress)
	}
}

func buildRegisterURL(serverAddress string, serverPort int) string {
	httpScheme, _, host := normalizeServerAddress(serverAddress)
	return fmt.Sprintf("%s://%s:%d/register", httpScheme, host, serverPort)
}

func buildWebSocketURL(serverAddress string, serverPort int, network string, username string, token string) string {
	_, wsScheme, host := normalizeServerAddress(serverAddress)
	return fmt.Sprintf("%s://%s:%d?network=%s&username=%s&token=%s", wsScheme, host, serverPort, url.QueryEscape(network), url.QueryEscape(username), url.QueryEscape(token))
}

func normalizeServerAddress(serverAddress string) (httpScheme, wsScheme, host string) {
	switch {
	case strings.HasPrefix(serverAddress, "wss://"), strings.HasPrefix(serverAddress, "https://"):
		httpScheme = "https"
		wsScheme = "wss"
	case strings.HasPrefix(serverAddress, "ws://"), strings.HasPrefix(serverAddress, "http://"):
		httpScheme = "http"
		wsScheme = "ws"
	default:
		httpScheme = "http"
		wsScheme = "ws"
	}

	host = strings.TrimPrefix(serverAddress, "wss://")
	host = strings.TrimPrefix(host, "ws://")
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	return httpScheme, wsScheme, host
}

func (c *OSCClient) setWebSocket(conn *websocket.Conn) {
	c.wsMu.Lock()
	defer c.wsMu.Unlock()
	c.wsConn = conn
}

func (c *OSCClient) clearWebSocket(conn *websocket.Conn) {
	c.wsMu.Lock()
	defer c.wsMu.Unlock()
	if c.wsConn == conn {
		c.wsConn = nil
	}
}

func (c *OSCClient) closeWebSocket() {
	c.wsMu.Lock()
	conn := c.wsConn
	c.wsMu.Unlock()
	if conn != nil {
		conn.Close()
	}
}

func (c *OSCClient) closeUDPListener() {
	if c.udpServer != nil {
		c.udpServer.CloseConnection()
	}
}

func (c *OSCClient) normalizeLocalDataMessage(msg *osc.Message) (*osc.Message, error) {
	param, value, err := extractLocalParamValue(msg.Arguments)
	if err != nil {
		return nil, err
	}

	return osc.NewMessage(
		"/"+c.cfg.Network,
		int32(c.getUserID()),
		param,
		value,
		c.cfg.Username,
		c.cfg.Network,
	), nil
}

func extractLocalParamValue(args []interface{}) (string, interface{}, error) {
	if len(args) >= 2 {
		if param, ok := args[0].(string); ok {
			return param, args[1], nil
		}
	}

	// Backward compatibility for older local app patches that sent:
	// [userid, param, value, performer, network]. Identity is ignored.
	if len(args) >= 3 {
		if param, ok := args[1].(string); ok {
			return param, args[2], nil
		}
	}

	return "", nil, fmt.Errorf("expected [param value]")
}

func (c *OSCClient) setUserID(userID int) {
	c.userIDMu.Lock()
	defer c.userIDMu.Unlock()
	c.userID = userID
}

func (c *OSCClient) getUserID() int {
	c.userIDMu.RLock()
	defer c.userIDMu.RUnlock()
	return c.userID
}

func (c *OSCClient) writeWebSocketMessage(conn *websocket.Conn, messageType int, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return conn.WriteMessage(messageType, data)
}

func (c *OSCClient) writeWebSocketControl(conn *websocket.Conn, messageType int, data []byte, deadline time.Time) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return conn.WriteControl(messageType, data, deadline)
}
