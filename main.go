package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

//go:embed index.html
var htmlPage string

type SystemStatus struct {
	Status      string  `json:"status"`
	OS          string  `json:"os"`
	Arch        string  `json:"arch"`
	CPUCores    int     `json:"cpu_cores"`
	Goroutines  int     `json:"goroutines"`
	MemoryAlloc float64 `json:"memory_alloc_mb"`
	SysMemory   float64 `json:"sys_memory_mb"`
	UptimeSec   int64   `json:"uptime_sec"`
	StressLevel string  `json:"stress_level"`
}

var (
	startTime    = time.Now()
	stressActive bool
	mu           sync.Mutex
)

func statusHandler(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	mu.Lock()
	stress := "Нормальная"
	if stressActive {
		stress = "ВЫСОКАЯ (Стресс-тест)"
	}
	mu.Unlock()

	status := SystemStatus{
		Status:      "Online",
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		CPUCores:    runtime.NumCPU(),
		Goroutines:  runtime.NumGoroutine(),
		MemoryAlloc: float64(m.Alloc) / 1024 / 1024,
		SysMemory:   float64(m.Sys) / 1024 / 1024,
		UptimeSec:   int64(time.Since(startTime).Seconds()),
		StressLevel: stress,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func stressHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	if stressActive {
		mu.Unlock()
		return
	}
	stressActive = true
	mu.Unlock()

	go func() {
		dummy := make([][]byte, 0)
		for i := 0; i < 25; i++ {
			dummy = append(dummy, make([]byte, 1024*1024))
			go func() { time.Sleep(5 * time.Second) }()
			time.Sleep(150 * time.Millisecond)
		}
		time.Sleep(1500 * time.Millisecond)
		dummy = nil
		runtime.GC()

		mu.Lock()
		stressActive = false
		mu.Unlock()
	}()

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

// Сохранение обращений из формы в файл tickets.txt
func supportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		return
	}
	var req struct {
		Email   string `json:"email"`
		Message string `json:"message"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	f, err := os.OpenFile("tickets.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		entry := fmt.Sprintf("[%s] От: %s | Сообщение: %s\n", time.Now().Format("02.01.2006 15:04:05"), req.Email, req.Message)
		f.WriteString(entry)
	}
	w.WriteHeader(http.StatusOK)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, htmlPage)
}

func openBrowser(url string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	case "linux":
		exec.Command("xdg-open", url).Start()
	}
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/v1/status", statusHandler)
	http.HandleFunc("/api/v1/stress", stressHandler)
	http.HandleFunc("/api/v1/support", supportHandler)

	port := ":8080"
	url := "http://localhost" + port
	fmt.Println("Log-Pulse запущен! Открываю приложение:", url)

	go func() {
		time.Sleep(500 * time.Millisecond)
		openBrowser(url)
	}()

	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Println("Ошибка запуска:", err)
	}
}
