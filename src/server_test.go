package fzf

import (
	"net"
	"os"
	"strings"
	"testing"
)

func TestParseListenAddress(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected listenAddress
		wantErr  bool
	}{
		{
			name:     "port only",
			input:    "8080",
			expected: listenAddress{"localhost", 8080, ""},
			wantErr:  false,
		},
		{
			name:     "host and port",
			input:    "localhost:8080",
			expected: listenAddress{"localhost", 8080, ""},
			wantErr:  false,
		},
		{
			name:     "ip and port",
			input:    "127.0.0.1:9000",
			expected: listenAddress{"127.0.0.1", 9000, ""},
			wantErr:  false,
		},
		{
			name:     "empty host with port",
			input:    ":8080",
			expected: listenAddress{"localhost", 8080, ""},
			wantErr:  false,
		},
		{
			name:     "unix socket",
			input:    "/tmp/fzf.sock",
			expected: listenAddress{"", 0, "/tmp/fzf.sock"},
			wantErr:  false,
		},
		{
			name:     "invalid port too high",
			input:    "65536",
			expected: defaultListenAddr,
			wantErr:  true,
		},
		{
			name:     "invalid port negative",
			input:    "-1",
			expected: defaultListenAddr,
			wantErr:  true,
		},
		{
			name:     "invalid port non-numeric",
			input:    "abc",
			expected: defaultListenAddr,
			wantErr:  true,
		},
		{
			name:     "invalid format too many colons",
			input:    "localhost:8080:extra",
			expected: defaultListenAddr,
			wantErr:  true,
		},
		{
			name:     "zero port",
			input:    "0",
			expected: listenAddress{"localhost", 0, ""},
			wantErr:  false,
		},
		{
			name:     "max valid port",
			input:    "65535",
			expected: listenAddress{"localhost", 65535, ""},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseListenAddress(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseListenAddress(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.host != tt.expected.host || result.port != tt.expected.port || result.sock != tt.expected.sock {
					t.Errorf("parseListenAddress(%q) = %+v, want %+v", tt.input, result, tt.expected)
				}
			}
		})
	}
}

func TestListenAddressIsLocal(t *testing.T) {
	tests := []struct {
		name     string
		addr     listenAddress
		expected bool
	}{
		{
			name:     "localhost is local",
			addr:     listenAddress{"localhost", 8080, ""},
			expected: true,
		},
		{
			name:     "127.0.0.1 is local",
			addr:     listenAddress{"127.0.0.1", 8080, ""},
			expected: true,
		},
		{
			name:     "unix socket is local",
			addr:     listenAddress{"", 0, "/tmp/fzf.sock"},
			expected: true,
		},
		{
			name:     "external ip is not local",
			addr:     listenAddress{"192.168.1.1", 8080, ""},
			expected: false,
		},
		{
			name:     "0.0.0.0 is not local",
			addr:     listenAddress{"0.0.0.0", 8080, ""},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.addr.IsLocal()
			if result != tt.expected {
				t.Errorf("IsLocal() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseGetParams(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		expected getParams
	}{
		{
			name:     "empty query",
			query:    "",
			expected: getParams{limit: 100, offset: 0},
		},
		{
			name:     "limit only",
			query:    "limit=50",
			expected: getParams{limit: 50, offset: 0},
		},
		{
			name:     "offset only",
			query:    "offset=20",
			expected: getParams{limit: 100, offset: 20},
		},
		{
			name:     "both limit and offset",
			query:    "limit=50&offset=20",
			expected: getParams{limit: 50, offset: 20},
		},
		{
			name:     "invalid limit value",
			query:    "limit=abc",
			expected: getParams{limit: 100, offset: 0},
		},
		{
			name:     "invalid offset value",
			query:    "offset=xyz",
			expected: getParams{limit: 100, offset: 0},
		},
		{
			name:     "unknown params",
			query:    "foo=bar&limit=30",
			expected: getParams{limit: 30, offset: 0},
		},
		{
			name:     "multiple params with same key",
			query:    "limit=10&limit=20",
			expected: getParams{limit: 20, offset: 0},
		},
		{
			name:     "negative limit",
			query:    "limit=-5",
			expected: getParams{limit: -5, offset: 0},
		},
		{
			name:     "negative offset",
			query:    "offset=-10",
			expected: getParams{limit: 100, offset: -10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseGetParams(tt.query)
			if result.limit != tt.expected.limit || result.offset != tt.expected.offset {
				t.Errorf("parseGetParams(%q) = %+v, want %+v", tt.query, result, tt.expected)
			}
		})
	}
}

func TestHttpServerUnauthorized(t *testing.T) {
	server := httpServer{
		apiKey:        []byte("secret"),
		actionChannel: make(chan []*action, 1),
		getHandler:    func(params getParams) string { return "" },
	}

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	go func() {
		conn2.Write([]byte("POST / HTTP/1.1\r\nContent-Length: 5\r\n\r\nhello"))
	}()

	response := server.handleHttpRequest(conn1)
	if !strings.Contains(response, "401 Unauthorized") {
		t.Errorf("Expected 401 Unauthorized, got: %s", response)
	}
}

func TestHttpServerBadRequest(t *testing.T) {
	server := httpServer{
		apiKey:        nil,
		actionChannel: make(chan []*action, 1),
		getHandler:    func(params getParams) string { return "" },
	}

	tests := []struct {
		name    string
		request string
		check   string
	}{
		{
			name:    "invalid method",
			request: "PUT / HTTP/1.1\r\n\r\n",
			check:   "400 Bad Request",
		},
		{
			name:    "POST without content-length",
			request: "POST / HTTP/1.1\r\n\r\n{}",
			check:   "content-length header missing",
		},
		{
			name:    "invalid content-length",
			request: "POST / HTTP/1.1\r\nContent-Length: abc\r\n\r\n{}",
			check:   "invalid content length",
		},
		{
			name:    "content-length too large",
			request: "POST / HTTP/1.1\r\nContent-Length: 2097152\r\n\r\n{}",
			check:   "invalid content length",
		},
		{
			name:    "empty POST body",
			request: "POST / HTTP/1.1\r\nContent-Length: 1\r\n\r\n ",
			check:   "unknown action",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conn1, conn2 := net.Pipe()
			defer conn1.Close()
			defer conn2.Close()

			go func() {
				conn2.Write([]byte(tt.request))
			}()

			response := server.handleHttpRequest(conn1)
			if !strings.Contains(response, tt.check) {
				t.Errorf("Expected %q in response, got: %s", tt.check, response)
			}
		})
	}
}

func TestHttpServerGetRequest(t *testing.T) {
	server := httpServer{
		apiKey:        nil,
		actionChannel: make(chan []*action, 1),
		getHandler:    func(params getParams) string { return `{"status":"ok"}` },
	}

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	go func() {
		conn2.Write([]byte("GET /?limit=10&offset=5 HTTP/1.1\r\n\r\n"))
	}()

	response := server.handleHttpRequest(conn1)
	if !strings.Contains(response, "200 OK") {
		t.Errorf("Expected 200 OK, got: %s", response)
	}
	if !strings.Contains(response, "application/json") {
		t.Errorf("Expected JSON content type, got: %s", response)
	}
}

func TestHttpServerValidPostRequest(t *testing.T) {
	server := httpServer{
		apiKey:        nil,
		actionChannel: make(chan []*action, 1),
		getHandler:    func(params getParams) string { return "" },
	}

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// "select-all+accept" = s-e-l-e-c-t-'-a-l-l-+-a-c-c-e-p-t = 17 characters
	go func() {
		conn2.Write([]byte("POST / HTTP/1.1\r\nContent-Length: 17\r\n\r\nselect-all+accept"))
	}()

	response := server.handleHttpRequest(conn1)
	if !strings.Contains(response, "200 OK") {
		t.Errorf("Expected 200 OK, got: %s", response)
	}
}

func TestHttpServerWithValidApiKey(t *testing.T) {
	os.Setenv("FZF_API_KEY", "secret")
	defer os.Unsetenv("FZF_API_KEY")

	server := httpServer{
		apiKey:        []byte("secret"),
		actionChannel: make(chan []*action, 1),
		getHandler:    func(params getParams) string { return "" },
	}

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// "select-all+accept" = s-e-l-e-c-t-'-a-l-l-+-a-c-c-e-p-t = 17 characters
	go func() {
		conn2.Write([]byte("POST / HTTP/1.1\r\nX-Api-Key: secret\r\nContent-Length: 17\r\n\r\nselect-all+accept"))
	}()

	response := server.handleHttpRequest(conn1)
	if !strings.Contains(response, "200 OK") {
		t.Errorf("Expected 200 OK with valid API key, got: %s", response)
	}
}

func TestHttpServerWithInvalidApiKey(t *testing.T) {
	server := httpServer{
		apiKey:        []byte("secret"),
		actionChannel: make(chan []*action, 1),
		getHandler:    func(params getParams) string { return "" },
	}

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	// "select-all+accept" = s-e-l-e-c-t-'-a-l-l-+-a-c-c-e-p-t = 17 characters
	go func() {
		conn2.Write([]byte("POST / HTTP/1.1\r\nX-Api-Key: wrong\r\nContent-Length: 17\r\n\r\nselect-all+accept"))
	}()

	response := server.handleHttpRequest(conn1)
	if !strings.Contains(response, "401 Unauthorized") {
		t.Errorf("Expected 401 Unauthorized with invalid API key, got: %s", response)
	}
}

func TestGetRegex(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		matches bool
	}{
		{
			name:    "valid GET root",
			input:   "GET / HTTP/1.1",
			matches: true,
		},
		{
			name:    "valid GET with query",
			input:   "GET /?limit=10 HTTP/1.1",
			matches: true,
		},
		{
			name:    "valid GET with complex query",
			input:   "GET /?limit=10&offset=20 HTTP/1.1",
			matches: true,
		},
		{
			name:    "POST is not GET",
			input:   "POST / HTTP/1.1",
			matches: false,
		},
		{
			name:    "invalid path",
			input:   "GET /api HTTP/1.1",
			matches: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match := getRegex.MatchString(tt.input)
			if match != tt.matches {
				t.Errorf("getRegex.MatchString(%q) = %v, want %v", tt.input, match, tt.matches)
			}
		})
	}
}

func TestGetRegexSubmatch(t *testing.T) {
	input := "GET /?limit=10&offset=20 HTTP/1.1"
	match := getRegex.FindStringSubmatch(input)

	if len(match) < 2 {
		t.Fatal("Expected at least one submatch")
	}

	if match[1] != "limit=10&offset=20" {
		t.Errorf("Expected query params, got %q", match[1])
	}
}

func TestAnswerFunction(t *testing.T) {
	server := httpServer{
		apiKey:        nil,
		actionChannel: make(chan []*action, 1),
		getHandler:    func(params getParams) string { return "" },
	}

	conn1, conn2 := net.Pipe()
	defer conn1.Close()
	defer conn2.Close()

	go func() {
		conn2.Write([]byte("GET / HTTP/1.1\r\n\r\n"))
	}()

	response := server.handleHttpRequest(conn1)
	if !strings.Contains(response, "Content-Length:") {
		t.Errorf("Response should contain Content-Length header, got: %s", response)
	}
}
