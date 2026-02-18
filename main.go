package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Response struct defines the JSON response structure
type Response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

// helloHandler handles requests to the root path "/"
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Set content type header
	w.Header().Set("Content-Type", "text/plain")
	
	// Write response
	fmt.Fprintf(w, "Hello World! Welcome to Go!")
}

// apiHelloHandler handles requests to "/api/hello" and returns JSON
func apiHelloHandler(w http.ResponseWriter, r *http.Request) {
	// Create response struct
	response := Response{
		Message: "Hello from Go API!",
		Status:  "success",
	}
	
	// Set content type to JSON
	w.Header().Set("Content-Type", "application/json")
	
	// Encode response to JSON and send
	json.NewEncoder(w).Encode(response)
}

// getContentType returns the appropriate Content-Type header based on file extension
func getContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".mp3":
		return "audio/mpeg"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ogg":
		return "audio/ogg"
	case ".wav":
		return "audio/wav"
	case ".avi":
		return "video/x-msvideo"
	case ".mov":
		return "video/quicktime"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".pdf":
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

// mediaHandler serves media files from the media directory
func mediaHandler(w http.ResponseWriter, r *http.Request) {
	// Get the requested file path (remove leading /media/)
	filePath := strings.TrimPrefix(r.URL.Path, "/media/")
	
	// Security: prevent directory traversal attacks
	if strings.Contains(filePath, "..") {
		http.Error(w, "Invalid file path", http.StatusBadRequest)
		return
	}
	
	// Construct full file path
	fullPath := filepath.Join("media", filePath)
	
	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	
	// Set appropriate Content-Type header
	contentType := getContentType(fullPath)
	w.Header().Set("Content-Type", contentType)
	
	// Set headers for media playback (allows seeking/streaming)
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	
	// Serve the file
	http.ServeFile(w, r, fullPath)
}

// mediaListHandler returns a list of available media files
func mediaListHandler(w http.ResponseWriter, r *http.Request) {
	// Read media directory
	files, err := os.ReadDir("media")
	if err != nil {
		http.Error(w, "Media directory not found", http.StatusNotFound)
		return
	}
	
	// Create list of media files
	var fileList []map[string]string
	for _, file := range files {
		if !file.IsDir() {
			fileList = append(fileList, map[string]string{
				"name": file.Name(),
				"url":  "/media/" + file.Name(),
				"type": getContentType(file.Name()),
			})
		}
	}
	
	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"files": fileList,
		"count": len(fileList),
	})
}

// playerHandler serves an HTML page with a media player
func playerHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go Media Player</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
        }
        .player {
            margin: 20px 0;
            text-align: center;
        }
        video, audio {
            width: 100%;
            max-width: 600px;
            margin: 20px 0;
        }
        .file-list {
            margin-top: 30px;
        }
        .file-item {
            padding: 10px;
            margin: 5px 0;
            background: #f9f9f9;
            border-radius: 5px;
            cursor: pointer;
        }
        .file-item:hover {
            background: #e9e9e9;
        }
        .instructions {
            background: #e3f2fd;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 20px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🎵 Go Media Player</h1>
        
        <div class="instructions">
            <h3>How to use:</h3>
            <ol>
                <li>Place your media files (MP3, MP4, etc.) in the <code>media</code> folder</li>
                <li>Click on a file below to play it</li>
                <li>Or use the direct URL: <code>http://localhost:8080/media/yourfile.mp3</code></li>
            </ol>
        </div>
        
        <div class="player" id="player">
            <p>Select a media file from the list below to play</p>
        </div>
        
        <div class="file-list">
            <h3>Available Media Files:</h3>
            <div id="fileList">Loading...</div>
        </div>
    </div>
    
    <script>
        // Load and display media files
        fetch('/api/media/list')
            .then(response => response.json())
            .then(data => {
                const fileListDiv = document.getElementById('fileList');
                if (data.files.length === 0) {
                    fileListDiv.innerHTML = '<p>No media files found. Add files to the <code>media</code> folder.</p>';
                    return;
                }
                
                let html = '';
                data.files.forEach(file => {
                    html += '<div class="file-item" onclick="playMedia(\'' + file.url + '\', \'' + file.type + '\')">';
                    html += '<strong>' + file.name + '</strong> (' + file.type + ')';
                    html += '</div>';
                });
                fileListDiv.innerHTML = html;
            })
            .catch(error => {
                document.getElementById('fileList').innerHTML = '<p>Error loading media files.</p>';
            });
        
        function playMedia(url, type) {
            const playerDiv = document.getElementById('player');
            let html = '<h3>Now Playing:</h3>';
            
            if (type.startsWith('video/')) {
                html += '<video controls autoplay><source src="' + url + '" type="' + type + '">Your browser does not support video.</video>';
            } else if (type.startsWith('audio/')) {
                html += '<audio controls autoplay><source src="' + url + '" type="' + type + '">Your browser does not support audio.</audio>';
            } else {
                html += '<p>File type not supported for playback: ' + type + '</p>';
                html += '<p><a href="' + url + '" target="_blank">Download file</a></p>';
            }
            
            playerDiv.innerHTML = html;
        }
    </script>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

// main is the entry point of the program
func main() {
	// Create media directory if it doesn't exist
	if _, err := os.Stat("media"); os.IsNotExist(err) {
		os.Mkdir("media", 0755)
		fmt.Println("Created 'media' directory for media files")
	}
	
	// Register route handlers
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/api/hello", apiHelloHandler)
	http.HandleFunc("/api/media/list", mediaListHandler)
	http.HandleFunc("/media/", mediaHandler)
	http.HandleFunc("/player", playerHandler)
	
	// Print server start message
	fmt.Println("Server starting on http://localhost:8080")
	fmt.Println("Visit http://localhost:8080 to see Hello World")
	fmt.Println("Visit http://localhost:8080/api/hello for JSON response")
	fmt.Println("Visit http://localhost:8080/player for Media Player")
	fmt.Println("Place media files in the 'media' folder to play them")
	
	// Start server on port 8080
	// log.Fatal will log any errors and exit if server fails to start
	log.Fatal(http.ListenAndServe(":8080", nil))
}

