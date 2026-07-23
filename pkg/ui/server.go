package ui

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"webarchiver/pkg/proxy"
	"webarchiver/pkg/storage"
)

type Server struct {
	ProxyAddr string
	UIAddr    string
	Engine    *proxy.Engine
	Storage   *storage.Storage
}

func NewServer(uiAddr, proxyAddr string, engine *proxy.Engine, storage *storage.Storage) *Server {
	return &Server{
		ProxyAddr: proxyAddr,
		UIAddr:    uiAddr,
		Engine:    engine,
		Storage:   storage,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/mode", s.handleMode)
	mux.HandleFunc("/api/clear", s.handleClear)
	mux.HandleFunc("/api/sites", s.handleSites)
	mux.HandleFunc("/ca.crt", s.handleDownloadCA)

	srv := &http.Server{
		Addr:         s.UIAddr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("UI Server listening on http://%s", s.UIAddr)
	return srv.ListenAndServe()
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.New("index").Parse(indexHTML)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := struct {
		ProxyAddr string
	}{
		ProxyAddr: s.ProxyAddr,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, data)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := struct {
		Mode      string `json:"mode"`
		ProxyAddr string `json:"proxy_addr"`
	}{
		Mode:      string(s.Engine.GetMode()),
		ProxyAddr: s.ProxyAddr,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (s *Server) handleMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mode := proxy.Mode(req.Mode)
	if mode != proxy.ModePassThrough && mode != proxy.ModeRecord && mode != proxy.ModeArchive {
		http.Error(w, "Invalid mode", http.StatusBadRequest)
		return
	}

	s.Engine.SetMode(mode)
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := s.Storage.Clear(); err != nil {
		http.Error(w, fmt.Sprintf("Failed to clear storage: %v", err), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleSites(w http.ResponseWriter, r *http.Request) {
	sites, err := s.Storage.ListSites()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sites)
}

func (s *Server) handleDownloadCA(w http.ResponseWriter, r *http.Request) {
	caPath, err := filepath.Abs("ca.crt")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename=ca.crt")
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	http.ServeFile(w, r, caPath)
}

const indexHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>WebArchiver</title>
    <style>
        :root {
            --bg-color: #121212;
            --panel-bg: #1e1e1e;
            --text-primary: #ffffff;
            --text-secondary: #a0a0a0;
            --accent: #4caf50;
            --accent-hover: #45a049;
            --danger: #f44336;
            --danger-hover: #da190b;
            --border: #333;
        }

        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background-color: var(--bg-color);
            color: var(--text-primary);
            margin: 0;
            padding: 0;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
        }

        .container {
            background-color: var(--panel-bg);
            border-radius: 8px;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.5);
            width: 90%;
            max-width: 600px;
            padding: 30px;
            border: 1px solid var(--border);
        }

        h1 {
            margin-top: 0;
            font-size: 24px;
            text-align: center;
            border-bottom: 1px solid var(--border);
            padding-bottom: 15px;
            margin-bottom: 25px;
        }

        .status-panel {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 25px;
            padding: 15px;
            background-color: rgba(255, 255, 255, 0.05);
            border-radius: 6px;
        }

        .status-item {
            display: flex;
            flex-direction: column;
        }

        .status-label {
            font-size: 12px;
            color: var(--text-secondary);
            margin-bottom: 5px;
            text-transform: uppercase;
        }

        .status-value {
            font-size: 16px;
            font-weight: bold;
        }

        .indicator {
            display: inline-block;
            width: 10px;
            height: 10px;
            border-radius: 50%;
            background-color: var(--accent);
            margin-right: 8px;
        }

        .controls {
            margin-bottom: 30px;
        }

        .mode-selector {
            display: flex;
            background-color: rgba(0,0,0,0.2);
            border-radius: 6px;
            overflow: hidden;
            border: 1px solid var(--border);
        }

        .mode-btn {
            flex: 1;
            padding: 12px;
            background: none;
            border: none;
            color: var(--text-secondary);
            cursor: pointer;
            font-size: 14px;
            transition: all 0.3s;
        }

        .mode-btn:hover {
            background-color: rgba(255,255,255,0.05);
        }

        .mode-btn.active {
            background-color: var(--border);
            color: var(--text-primary);
            font-weight: bold;
        }

        .actions {
            display: flex;
            gap: 15px;
            margin-bottom: 25px;
        }

        .btn {
            flex: 1;
            padding: 10px 15px;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            font-weight: 600;
            text-align: center;
            text-decoration: none;
            transition: background-color 0.2s;
            font-size: 14px;
        }

        .btn-primary {
            background-color: var(--border);
            color: var(--text-primary);
            border: 1px solid #444;
        }

        .btn-primary:hover {
            background-color: #444;
        }

        .btn-danger {
            background-color: transparent;
            color: var(--danger);
            border: 1px solid var(--danger);
        }

        .btn-danger:hover {
            background-color: var(--danger);
            color: white;
        }

        .site-list {
            max-height: 200px;
            overflow-y: auto;
            border: 1px solid var(--border);
            border-radius: 6px;
            background-color: rgba(0,0,0,0.2);
        }

        .site-list-item {
            padding: 10px 15px;
            border-bottom: 1px solid var(--border);
            display: flex;
            justify-content: space-between;
            font-size: 14px;
            word-break: break-all;
        }

        .site-list-item:last-child {
            border-bottom: none;
        }

        .site-count {
            color: var(--text-secondary);
            font-size: 12px;
            white-space: nowrap;
            margin-left: 15px;
        }

        h3 {
            font-size: 16px;
            margin-bottom: 10px;
            color: var(--text-secondary);
        }
    </style>
</head>
<body>

    <div class="container">
        <h1>WebArchiver</h1>

        <div class="status-panel">
            <div class="status-item">
                <span class="status-label">Proxy Address</span>
                <span class="status-value"><span class="indicator"></span>{{.ProxyAddr}}</span>
            </div>
            <div class="status-item" style="align-items: flex-end;">
                <span class="status-label">Current Mode</span>
                <span class="status-value" id="currentModeDisplay">Loading...</span>
            </div>
        </div>

        <div class="controls">
            <h3 style="margin-top:0">Operational Mode</h3>
            <div class="mode-selector">
                <button class="mode-btn" onclick="setMode('Pass-Through')" id="btn-Pass-Through">Pass-Through</button>
                <button class="mode-btn" onclick="setMode('Record')" id="btn-Record">Record</button>
                <button class="mode-btn" onclick="setMode('Archive')" id="btn-Archive">Archive (Offline)</button>
            </div>
        </div>

        <div class="actions">
            <a href="/ca.crt" class="btn btn-primary">Download Root CA</a>
            <button class="btn btn-danger" onclick="clearCache()">Clear Archive</button>
        </div>

        <div>
            <h3>Archived Sites</h3>
            <div class="site-list" id="siteList">
                <div style="padding: 15px; text-align: center; color: var(--text-secondary);">Loading...</div>
            </div>
        </div>
    </div>

    <script>
        function updateStatus() {
            fetch('/api/status')
                .then(r => r.json())
                .then(data => {
                    document.getElementById('currentModeDisplay').textContent = data.mode;
                    document.querySelectorAll('.mode-btn').forEach(btn => btn.classList.remove('active'));
                    const activeBtn = document.getElementById('btn-' + data.mode);
                    if(activeBtn) activeBtn.classList.add('active');
                });
        }

        function setMode(mode) {
            fetch('/api/mode', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ mode: mode })
            }).then(() => updateStatus());
        }

        function clearCache() {
            if(confirm('Are you sure you want to clear all archived data?')) {
                fetch('/api/clear', { method: 'POST' })
                    .then(() => {
                        alert('Archive cleared');
                        loadSites();
                    });
            }
        }

        function loadSites() {
            fetch('/api/sites')
                .then(r => r.json())
                .then(sites => {
                    const list = document.getElementById('siteList');
                    list.innerHTML = '';
                    if(!sites || sites.length === 0) {
                        list.innerHTML = '<div style="padding: 15px; text-align: center; color: #a0a0a0;">No sites archived yet.</div>';
                        return;
                    }
                    sites.forEach(site => {
                        const div = document.createElement('div');
                        div.className = 'site-list-item';

                        const urlSpan = document.createElement('span');
                        urlSpan.textContent = site.URL;

                        const countSpan = document.createElement('span');
                        countSpan.className = 'site-count';
                        countSpan.textContent = site.Count + ' requests';

                        div.appendChild(urlSpan);
                        div.appendChild(countSpan);
                        list.appendChild(div);
                    });
                });
        }

        // Init
        updateStatus();
        loadSites();
        setInterval(updateStatus, 5000);
    </script>
</body>
</html>
`
