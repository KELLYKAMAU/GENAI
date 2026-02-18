# Getting Started with Go (Golang) – A Beginner's Guide

## 1. Title & Objective

### What technology did you choose?
**Go (Golang)** - A statically typed, compiled programming language designed at Google.

### Why did you choose it?
- **Simple syntax**: Easy to learn for beginners, similar to C but with modern features
- **Fast compilation**: Compiles quickly to a single binary
- **Concurrency built-in**: Excellent support for concurrent programming with goroutines
- **Growing popularity**: Widely used in cloud services, microservices, and DevOps tools
- **Great tooling**: Excellent standard library and developer tools

### What's the end goal?
Create a simple HTTP web server that serves a "Hello World" message and demonstrates basic Go concepts including:
- Package structure
- HTTP server setup
- Request handling
- JSON responses

## 2. Quick Summary of the Technology

### What is Go?
Go (also known as Golang) is an open-source programming language developed by Google engineers Robert Griesemer, Rob Pike, and Ken Thompson. It was designed to combine the performance and safety of compiled languages like C++ with the simplicity and ease of use of interpreted languages like Python.

### Where is it used?
- **Backend services**: Web servers, APIs, microservices
- **Cloud infrastructure**: Docker, Kubernetes, Terraform
- **DevOps tools**: Monitoring, logging, automation tools
- **Networking**: High-performance network applications
- **Data processing**: ETL pipelines, data analysis tools

### One real-world example
**Docker** - The containerization platform is written in Go, leveraging its ability to create fast, efficient system-level tools.

## 3. System Requirements

### Operating System
- **Windows**: Windows 7 or later
- **macOS**: macOS 10.13 or later
- **Linux**: Most modern distributions

### Tools/Editors Required
- **Go compiler**: Version 1.19 or later (we'll install this)
- **Text Editor**: VS Code (recommended), GoLand, Vim, or any text editor
- **Terminal**: Command prompt (Windows) or Terminal (macOS/Linux)

### Optional but Recommended
- **VS Code with Go extension**: For better IDE support
- **Git**: For version control

## 4. Installation & Setup Instructions

### Step 1: Install Go

#### Windows:
1. Visit https://go.dev/dl/
2. Download the Windows installer (`.msi` file)
3. Run the installer and follow the prompts
4. The installer will add Go to your PATH automatically

#### macOS:
```bash
# Using Homebrew (recommended)
brew install go

# Or download from https://go.dev/dl/
```

#### Linux:
```bash
# Download and extract
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc or ~/.zshrc)
export PATH=$PATH:/usr/local/go/bin
```

### Step 2: Verify Installation

Open your terminal and run:
```bash
go version
```

You should see output like: `go version go1.21.5 windows/amd64`

### Step 3: Set Up Your Workspace (Optional but Recommended)

Go uses a workspace structure. Set your GOPATH:
```bash
# Windows (PowerShell)
$env:GOPATH = "$HOME\go"
$env:PATH += ";$env:GOPATH\bin"

# macOS/Linux
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin
```

### Step 4: Create Your First Project

```bash
# Create project directory
mkdir go-beginners-toolkit
cd go-beginners-toolkit

# Initialize Go module
go mod init go-beginners-toolkit
```

## 5. Minimal Working Example

### What the example does:
This example creates a simple HTTP web server that:
- Listens on port `8080`
- Responds to GET requests at `/` with a "Hello World" message
- Responds to GET requests at `/api/hello` with a JSON response
- **Serves media files** (audio, video, images) from the `media` directory
- Provides a **web-based media player** interface at `/player`
- Lists available media files via `/api/media/list` API endpoint
- Demonstrates basic Go concepts: packages, functions, HTTP handlers, JSON encoding, file serving, and directory operations

### Code with inline comments:

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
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

// main is the entry point of the program
func main() {
	// Register route handlers
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/api/hello", apiHelloHandler)
	
	// Print server start message
	fmt.Println("Server starting on http://localhost:8080")
	fmt.Println("Visit http://localhost:8080 to see Hello World")
	fmt.Println("Visit http://localhost:8080/api/hello for JSON response")
	
	// Start server on port 8080
	// log.Fatal will log any errors and exit if server fails to start
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Expected Output:

#### Terminal Output:
```
Server starting on http://localhost:8080
Visit http://localhost:8080 to see Hello World
Visit http://localhost:8080/api/hello for JSON response
```

#### Browser Output (http://localhost:8080):
```
Hello World! Welcome to Go!
```

#### Browser/API Output (http://localhost:8080/api/hello):
```json
{
  "message": "Hello from Go API!",
  "status": "success"
}
```

#### Media Player (http://localhost:8080/player):
A web interface that displays all media files in the `media` folder and allows you to play them directly in the browser.

### How to Run:

1. Save the code to `main.go`
2. Run the server:
   ```bash
   go run main.go
   ```
3. Open your browser and visit:
   - `http://localhost:8080` - Hello World message
   - `http://localhost:8080/api/hello` - JSON API response
   - `http://localhost:8080/player` - Media Player interface
4. **To play media files:**
   - Place your media files (MP3, MP4, etc.) in the `media` folder
   - Visit `http://localhost:8080/player` to see and play them
   - Or access files directly: `http://localhost:8080/media/yourfile.mp3`

### Build an Executable:

To create a standalone executable:
```bash
# Build for current platform
go build -o server main.go

# Run the executable
./server        # macOS/Linux
server.exe      # Windows
```

## 6. AI Prompt Journal

### Prompt 1: Initial Learning
**Prompt used:**
> "Give me a step-by-step guide to create a simple HTTP web server in Go that serves a Hello World message and a JSON API endpoint. Include code examples with comments explaining each part."

**AI's response summary:**
The AI provided a comprehensive guide covering:
- Package structure and imports
- HTTP handler functions
- JSON encoding
- Server setup and routing
- Error handling

**Your evaluation:**
Extremely helpful for understanding Go's HTTP package and how to structure a basic web server. The inline comments made it easy to understand each component.

---

### Prompt 2: Understanding Go Modules
**Prompt used:**
> "Explain Go modules and how to initialize a new Go project. What is go.mod and when do I need it?"

**AI's response summary:**
The AI explained:
- Go modules are the dependency management system
- `go mod init` creates a new module
- `go.mod` tracks dependencies
- Modules are required for Go 1.11+ projects

**Your evaluation:**
Clarified the modern Go project structure. Understanding modules is essential for any real-world Go project.

---

### Prompt 3: Troubleshooting Compilation Errors
**Prompt used:**
> "I'm getting 'package main is not in GOROOT' error. How do I fix this?"

**AI's response summary:**
The AI identified common causes:
- Missing `go mod init`
- Incorrect directory structure
- GOPATH/GOROOT misconfiguration
- Solution: Run `go mod init <module-name>` in project directory

**Your evaluation:**
Quickly resolved the issue. The AI provided multiple potential causes and solutions, making debugging easier.

---

### Prompt 4: JSON Response Best Practices
**Prompt used:**
> "What's the best way to return JSON responses in Go HTTP handlers? Show me an example with proper error handling."

**AI's response summary:**
The AI demonstrated:
- Using `encoding/json` package
- Struct tags for JSON field names
- Setting Content-Type headers
- Error handling with `json.NewEncoder`

**Your evaluation:**
Improved code quality by showing proper JSON encoding patterns and error handling practices.

---

### Prompt 5: Understanding Goroutines (Bonus Learning)
**Prompt used:**
> "Explain goroutines in Go with a simple example. How are they different from threads?"

**AI's response summary:**
The AI explained:
- Goroutines are lightweight threads managed by Go runtime
- Started with `go` keyword
- More efficient than OS threads
- Example with concurrent HTTP requests

**Your evaluation:**
Great introduction to Go's concurrency model. While not used in the basic example, it's valuable knowledge for future projects.

## 7. Common Issues & Fixes

### Issue 1: "go: cannot find main module"
**Error:**
```
go: cannot find main module, but found .git/config in ...
```

**Solution:**
```bash
go mod init <module-name>
```
Initialize a Go module in your project directory.

---

### Issue 2: "package main is not in GOROOT"
**Error:**
```
package main is not in GOROOT (C:\Program Files\Go\src\main)
```

**Solution:**
- Ensure you're in the correct directory
- Run `go mod init <module-name>` if you haven't already
- Check that your file is named correctly (e.g., `main.go`)

---

### Issue 3: Port Already in Use
**Error:**
```
listen tcp :8080: bind: address already in use
```

**Solution:**
- Change the port in your code: `:8080` → `:8081`
- Or stop the process using port 8080:
  ```bash
  # Windows
  netstat -ano | findstr :8080
  taskkill /PID <PID> /F
  
  # macOS/Linux
  lsof -ti:8080 | xargs kill
  ```

---

### Issue 4: Import Errors
**Error:**
```
undefined: json
```

**Solution:**
- Ensure you've imported required packages:
  ```go
  import (
      "encoding/json"
      "net/http"
  )
  ```
- Run `go mod tidy` to ensure dependencies are resolved

---

### Issue 5: JSON Tags Not Working
**Error:**
JSON fields appear with uppercase names or don't appear at all.

**Solution:**
- Use struct tags with lowercase JSON field names:
  ```go
  type Response struct {
      Message string `json:"message"`
      Status  string `json:"status"`
  }
  ```
- Ensure struct fields are exported (start with capital letter)

---

### Issue 6: Handler Not Responding
**Error:**
Server starts but handlers don't respond.

**Solution:**
- Check route registration happens before `ListenAndServe`
- Verify handler function signature matches `http.HandlerFunc`
- Check for typos in route paths (`/` vs `/api/hello`)

---

### Additional Resources for Troubleshooting:
- [Go FAQ](https://go.dev/doc/faq)
- [Stack Overflow - Go Tag](https://stackoverflow.com/questions/tagged/go)
- [Go Forum](https://forum.golangbridge.org/)

## 8. References

### Official Documentation
- **Go Official Website**: https://go.dev/
- **Go Documentation**: https://go.dev/doc/
- **Go Tour (Interactive Tutorial)**: https://go.dev/tour/
- **Go Standard Library**: https://pkg.go.dev/std
- **Effective Go**: https://go.dev/doc/effective_go

### Video Tutorials
- **Go Programming Tutorial for Beginners**: [FreeCodeCamp Go Course](https://www.youtube.com/watch?v=YS4e4q9oBaU)
- **Learn Go in 3 Hours**: [TechWorld with Nana](https://www.youtube.com/watch?v=yyUHQIec83I)

### Helpful Blog Posts
- **Go by Example**: https://gobyexample.com/
- **A Tour of Go**: https://go.dev/tour/welcome/1
- **Go Web Examples**: https://gowebexamples.com/

### Books
- **"The Go Programming Language"** by Alan Donovan and Brian Kernighan
- **"Learning Go"** by Jon Bodner

### Community Resources
- **Go Blog**: https://go.dev/blog/
- **r/golang**: https://www.reddit.com/r/golang/
- **Go Slack Community**: https://gophers.slack.com/

### Tools & Extensions
- **VS Code Go Extension**: https://marketplace.visualstudio.com/items?itemName=golang.go
- **GoLand IDE**: https://www.jetbrains.com/go/

---

## 🎵 Media Player Feature

This toolkit includes a built-in media player that can serve and play various media files:

### Supported Media Formats:
- **Audio**: MP3, WAV, OGG
- **Video**: MP4, WebM, AVI, MOV
- **Images**: JPEG, PNG, GIF

### How to Use:
1. Place your media files in the `media` folder
2. Start the server: `go run main.go`
3. Visit `http://localhost:8080/player` to access the media player
4. Click on any file to play it in your browser

### API Endpoints:
- `GET /player` - Web-based media player interface
- `GET /media/{filename}` - Direct access to media files
- `GET /api/media/list` - JSON list of available media files

### Features:
- Automatic content-type detection
- Support for streaming (byte-range requests)
- Security: Prevents directory traversal attacks
- Clean, user-friendly interface

## 🚀 Next Steps

Now that you've completed the Hello World example, here are some ideas to continue learning:

1. **Add More Endpoints**: Create `/api/users`, `/api/posts`, etc.
2. **Add Database**: Connect to PostgreSQL or SQLite
3. **Add Middleware**: Implement logging, authentication
4. **Deploy**: Deploy to Heroku, AWS, or Google Cloud
5. **Learn Concurrency**: Experiment with goroutines and channels
6. **Build a CLI Tool**: Create a command-line application
7. **Explore Frameworks**: Try Gin, Echo, or Fiber for web development
8. **Enhance Media Player**: Add playlists, search, or upload functionality

---

## 📝 License

This project is open source and available for educational purposes.

---

## 👥 Contributing

Feel free to submit issues, fork the repository, and create pull requests for any improvements.

---

**Happy Coding with Go! 🎉**

