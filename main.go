package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type NotifyRequest struct {
	Message string `json:"message"`
}

// Broker manages SSE client connections and message broadcasting
type Broker struct {
	clients    map[chan string]bool
	register   chan chan string
	unregister chan chan string
	broadcast  chan string
	mu         sync.RWMutex
}

// NewBroker creates a new Broker instance
func NewBroker() *Broker {
	return &Broker{
		clients:    make(map[chan string]bool),
		register:   make(chan chan string),
		unregister: make(chan chan string),
		broadcast:  make(chan string),
	}
}

// Run starts the broker's event loop
func (b *Broker) Run() {
	for {
		select {
		case client := <-b.register:
			b.mu.Lock()
			b.clients[client] = true
			b.mu.Unlock()
		case client := <-b.unregister:
			b.mu.Lock()
			if _, ok := b.clients[client]; ok {
				delete(b.clients, client)
				close(client)
			}
			b.mu.Unlock()
		case msg := <-b.broadcast:
			b.mu.RLock()
			for client := range b.clients {
				select {
				case client <- msg:
				default:
					// Client buffer full, skip
				}
			}
			b.mu.RUnlock()
		}
	}
}

func main() {
	r := gin.Default()

	// Create and start the broker
	broker := NewBroker()
	go broker.Run()

	// Serve a simple HTML page
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, htmlPage)
	})

	// POST endpoint to send notifications
	r.POST("/notify", func(c *gin.Context) {
		req := NotifyRequest{}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		if req.Message == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
			return
		}
		broker.broadcast <- req.Message
		c.JSON(http.StatusOK, gin.H{"status": "message sent"})
	})

	// SSE endpoint
	r.GET("/events", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")

		// Create a channel for this client
		clientChan := make(chan string, 10)
		broker.register <- clientChan

		// Unregister on disconnect
		defer func() {
			broker.unregister <- clientChan
		}()

		// Listen for client disconnect
		clientGone := c.Request.Context().Done()

		for {
			select {
			case <-clientGone:
				return
			case msg := <-clientChan:
				c.SSEvent("message", msg)
				c.Writer.Flush()
			}
		}
	})

	_ = r.Run(":8080")
}

const htmlPage = `<!DOCTYPE html>
<html>
<head>
    <title>SSE Demo</title>
    <style>
        body { font-family: system-ui, sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; }
        h1 { color: #333; }
        #notify-form { margin-bottom: 20px; display: flex; gap: 10px; }
        #notify-form input { flex: 1; padding: 10px; border: 1px solid #ddd; border-radius: 4px; font-size: 14px; }
        #notify-form button { padding: 10px 20px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 14px; }
        #notify-form button:hover { background: #0056b3; }
        #messages { background: #f5f5f5; padding: 20px; border-radius: 8px; min-height: 200px; max-height: 400px; overflow-y: auto; }
        .message { padding: 8px 0; border-bottom: 1px solid #ddd; }
        .message:last-child { border-bottom: none; }
        #status { font-size: 12px; color: #666; margin-top: 10px; }
    </style>
</head>
<body>
    <h1>Server-Sent Events Demo</h1>
    <form id="notify-form">
        <input type="text" id="message-input" placeholder="Enter notification message..." required>
        <button type="submit">Send</button>
    </form>
    <div id="messages"></div>
    <div id="status">Connecting...</div>
    <script>
        const evtSource = new EventSource('/events');
        const messagesDiv = document.getElementById('messages');
        const statusDiv = document.getElementById('status');
        const form = document.getElementById('notify-form');
        const messageInput = document.getElementById('message-input');
        
        evtSource.addEventListener('open', function() {
            statusDiv.textContent = 'Connected';
            statusDiv.style.color = 'green';
        });
        
        evtSource.addEventListener('message', function(e) {
            const div = document.createElement('div');
            div.className = 'message';
            div.textContent = e.data;
            messagesDiv.appendChild(div);
            messagesDiv.scrollTop = messagesDiv.scrollHeight;
        });
        
        evtSource.onerror = function(e) {
            console.error('SSE error:', e);
            statusDiv.textContent = 'Disconnected - Reconnecting...';
            statusDiv.style.color = 'red';
        };
        
        form.addEventListener('submit', async function(e) {
            e.preventDefault();
            const message = messageInput.value.trim();
            if (!message) return;
            
            try {
                const response = await fetch('/notify', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ message: message })
                });
                if (response.ok) {
                    messageInput.value = '';
                } else {
                    const data = await response.json();
                    alert('Error: ' + (data.error || 'Unknown error'));
                }
            } catch (err) {
                alert('Failed to send notification: ' + err.message);
            }
        });
    </script>
</body>
</html>`
