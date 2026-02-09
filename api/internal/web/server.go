package web

import "net/http"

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

	//authorised endpoints
	sessionMux := http.NewServeMux()
	mainMux.Handle("/api/", authMiddleware(secretKey, http.StripPrefix("/api", sessionMux)))

	http.Handle("/", loggingMiddleware(corsMiddleware(mainMux)))
}

func joinSessionHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World"))
}
