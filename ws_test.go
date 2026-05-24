package siftingio

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func wsTestServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "")
		ctx := r.Context()
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var msg struct {
				Op      string   `json:"op"`
				Symbols []string `json:"symbols"`
			}
			if json.Unmarshal(data, &msg) != nil {
				continue
			}
			switch msg.Op {
			case "subscribe":
				_ = conn.Write(ctx, websocket.MessageText, []byte(`{"f":"ack"}`))
				for _, sym := range msg.Symbols {
					frame, _ := json.Marshal(map[string]any{"f": "tick", "s": sym, "p": "100", "t": 1})
					_ = conn.Write(ctx, websocket.MessageText, frame)
				}
			case "ping":
				_ = conn.Write(ctx, websocket.MessageText, []byte(`{"f":"pong"}`))
			}
		}
	}))
}

func TestWebSocketSubscribe(t *testing.T) {
	srv := wsTestServer()
	defer srv.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	c := New(WithAPIKey("k"), WithWSURL(wsURL))
	sock := c.WS(WithAutoReconnect(false))

	ticks := make(chan *Tick, 10)
	gotAck := make(chan struct{}, 1)
	sock.OnTick(func(tk *Tick) { ticks <- tk })
	sock.OnAck(func(json.RawMessage) {
		select {
		case gotAck <- struct{}{}:
		default:
		}
	})

	if err := sock.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer sock.Close()

	if err := sock.Subscribe(context.Background(), ProductCEX, "BTCUSDT", "ETHUSDT"); err != nil {
		t.Fatal(err)
	}

	select {
	case <-gotAck:
	case <-time.After(2 * time.Second):
		t.Fatal("no ack")
	}

	got := map[string]bool{}
	for i := 0; i < 2; i++ {
		select {
		case tk := <-ticks:
			got[tk.Symbol] = true
			if tk.Price != "100" {
				t.Errorf("price = %q", tk.Price)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timeout waiting for ticks")
		}
	}
	if !got["BTCUSDT"] || !got["ETHUSDT"] {
		t.Errorf("missing symbols: %v", got)
	}
}

func TestWebSocketURLCarriesKey(t *testing.T) {
	c := New(WithAPIKey("sft_abc"), WithWSURL("wss://stream.example.com/ws/v1"))
	u, err := c.wsURLWithKey(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if u != "wss://stream.example.com/ws/v1?key=sft_abc" {
		t.Errorf("url = %q", u)
	}
}
