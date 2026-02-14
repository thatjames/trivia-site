package web

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/thatjames/trivia-site/internal/sessions"
)

func init() {
	rand.Seed(int64(time.Now().Nanosecond()))
}

const sessionIdChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var (
	serverSessions      = make(map[string]sessions.Session)
	serverSessionsMutex = new(sync.Mutex)
)

type WebServerOpts struct {
	Address   string
	SecretKey string
}

type WebServer struct {
	opts WebServerOpts
}

func NewWebServer(opts WebServerOpts) *WebServer {
	return &WebServer{
		opts: opts,
	}
}

func (z *WebServer) Start() {
	initEndpoints([]byte(z.opts.SecretKey))
	go func() {
		if err := http.ListenAndServe(z.opts.Address, nil); err != nil {
			panic(err)
		}
	}()
}

func initEndpoints(secretKey []byte) {
	mainMux := http.NewServeMux()
	mainMux.HandleFunc("POST /join", joinSessionHandler)
	mainMux.HandleFunc("POST /create", createSessionHandler)

	//authorised endpoints
	sessionMux := http.NewServeMux()
	mainMux.Handle("/api/", authMiddleware(secretKey, http.StripPrefix("/api", sessionMux)))

	http.Handle("/", loggingMiddleware(corsMiddleware(mainMux)))
}

func joinSessionHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World"))
}

func createSessionHandler(w http.ResponseWriter, r *http.Request) {
	sessionCreateRequest := SessionCreateRequestDTO{}
	if err := json.NewDecoder(r.Body).Decode(&sessionCreateRequest); err != nil || sessionCreateRequest.Username == "" {
		log.Error("bad request for create session")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	id := randomSessionId(16)
	session := sessions.Session{
		Id: id,
	}
	serverSessionsMutex.Lock()
	serverSessions[id] = session
	serverSessionsMutex.Unlock()
	log.Debugf("Created session %s for %s", id, sessionCreateRequest.Username)
	sessionCreateResponse := SessionCreateResponseDTO{
		SessionId: id,
		JoinUrl:   "http://localhost:8080/sessions/" + id,
	}
	json.NewEncoder(w).Encode(sessionCreateResponse)
}

func randomSessionId(idLen int) string {
	b := make([]byte, idLen)
	for i := range b {
		b[i] = sessionIdChars[rand.Intn(len(sessionIdChars))]
	}
	return string(b)
}
