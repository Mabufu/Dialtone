package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
)

// OBS WebSocket 5, RPC version 1. Calls on a session are serialized by
// obsClient. We subscribe to no events, so each request has a single reply.
type obsSession struct {
	conn *websocket.Conn
	next uint64
}

type obsFields = map[string]any

type obsReply struct {
	Op   int `json:"op"`
	Data struct {
		RPC     int                               `json:"rpcVersion"`
		Version int                               `json:"negotiatedRpcVersion"`
		Auth    *struct{ Salt, Challenge string } `json:"authentication"`
		ID      string                            `json:"requestId"`
		Type    string                            `json:"requestType"`
		Status  struct {
			Result  bool
			Code    int
			Comment string
		} `json:"requestStatus"`
		Response json.RawMessage `json:"responseData"`
	} `json:"d"`
}

func obsHash(s string) string {
	hash := sha256.Sum256([]byte(s))
	return base64.StdEncoding.EncodeToString(hash[:])
}

func openOBS(port int, password string) (*obsSession, error) {
	if port < 1 || port > 65535 || len(password) > 1024 {
		return nil, errors.New("check the OBS port and password")
	}
	dialer := websocket.Dialer{HandshakeTimeout: 2 * time.Second, Subprotocols: []string{"obswebsocket.json"}}
	conn, _, err := dialer.Dial("ws://127.0.0.1:"+strconv.Itoa(port)+"/", nil)
	if err != nil {
		return nil, errors.New("cannot reach OBS Studio. Check the WebSocket server and port")
	}
	conn.SetReadLimit(4 << 20)
	deadline := time.Now().Add(3 * time.Second)
	conn.SetReadDeadline(deadline)
	conn.SetWriteDeadline(deadline)
	var hello, identified obsReply
	if conn.ReadJSON(&hello) != nil || hello.Op != 0 || hello.Data.RPC < 1 {
		conn.Close()
		return nil, errors.New("expected OBS WebSocket 5. Check your OBS version and port")
	}
	data := obsFields{"rpcVersion": 1, "eventSubscriptions": 0}
	if auth := hello.Data.Auth; auth != nil {
		if password == "" {
			conn.Close()
			return nil, errors.New("enter the server password from OBS WebSocket settings")
		}
		data["authentication"] = obsHash(obsHash(password+auth.Salt) + auth.Challenge)
	}
	if conn.WriteJSON(obsFields{"op": 1, "d": data}) != nil || conn.ReadJSON(&identified) != nil ||
		identified.Op != 2 || identified.Data.Version != 1 {
		conn.Close()
		return nil, errors.New("OBS could not authenticate. Check the server password")
	}
	return &obsSession{conn: conn}, nil
}

func (s *obsSession) close() {
	if s != nil && s.conn != nil {
		s.conn.Close()
		s.conn = nil
	}
}

var errOBSOffline = errors.New("OBS is offline. Open OBS Studio and check the connection in Actions")

func (s *obsSession) call(method string, args obsFields, out any) error {
	if s == nil || s.conn == nil {
		return errOBSOffline
	}
	s.next++
	id := strconv.FormatUint(s.next, 10)
	req := obsFields{"requestType": method, "requestId": id}
	if args != nil {
		req["requestData"] = args
	}
	deadline := time.Now().Add(2 * time.Second)
	s.conn.SetReadDeadline(deadline)
	s.conn.SetWriteDeadline(deadline)
	var reply obsReply
	if s.conn.WriteJSON(obsFields{"op": 6, "d": req}) != nil || s.conn.ReadJSON(&reply) != nil ||
		reply.Op != 7 || reply.Data.ID != id || reply.Data.Type != method {
		// A lost reply may mean the action already ran. Never replay it.
		s.close()
		return errors.New("OBS connection lost. Check OBS before repeating this action")
	}
	if st := reply.Data.Status; !st.Result {
		return fmt.Errorf("OBS %s failed (%d) %s", method, st.Code, st.Comment)
	}
	if out != nil && json.Unmarshal(reply.Data.Response, out) != nil {
		return fmt.Errorf("unexpected OBS response to %s", method)
	}
	return nil
}
