package receiver

import (
	"context"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/aymanbagabas/go-pty"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var seshmanager *scs.SessionManager

func initSesh() {
	seshmanager = scs.New()
	seshmanager.Lifetime = 24 * time.Hour
	seshmanager.Cookie.Persist = true
	seshmanager.Cookie.SameSite = http.SameSiteLaxMode
}

func TerminalWS(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	// check if already authed
	if seshmanager.Exists(ctx, "authenticated") && seshmanager.GetBool(ctx, "authenticated") {
		log.Println("User already authenticated")
	} else {
		// this is the auth part.
		_, data, err := conn.ReadMessage()
		log.Println(data)
		if err != nil {
			log.Fatalln("password reading error:  ", err)
			return
		}
		password := string(data)
		if password != "donttaptheglass" {
			log.Println("incorrect password")
			return
		}
		seshmanager.Put(ctx, "authenticated", true)
		log.Println("Authenticated User")
	}

	var shell string
	if runtime.GOOS == "windows" {
		shell = "cmd.exe"
	} else {
		shell = "zsh"
	}
	pt, err := pty.New()
	if err != nil {
		log.Println("PTY creation failed:", err)
		return
	}
	defer pt.Close()
	cmd := pt.CommandContext(context.Background(), shell)
	cmd.Env = os.Environ()
	if err := cmd.Start(); err != nil {
		log.Println("PTY command start failed:", err)
		return
	}
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := pt.Read(buf)
			if err != nil {
				log.Println("PTY read error:", err)
				break
			}
			log.Printf("Sending to WebSocket: %q", string(buf[:n]))
			if err := conn.WriteMessage(websocket.TextMessage, buf[:n]); err != nil {
				log.Println("WebSocket write error:", err)
				break
			}
		}
	}()
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			log.Println("WebSocket read error:", err)
			break
		}
		log.Println("Received from WebSocket: ", string(data))
		if _, err := pt.Write(data); err != nil {
			log.Println("PTY write error:", err)
			break
		}
	}
	_ = cmd.Process.Kill()
}
