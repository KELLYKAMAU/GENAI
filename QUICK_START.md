# Quick Start Guide

Get up and running with this Go beginners toolkit in 5 minutes!

## Prerequisites Check

Before starting, ensure you have Go installed:

```bash
go version
```

If you see an error, follow the installation instructions in the [README.md](README.md).

## Step-by-Step Setup

### 1. Clone or Download This Project

```bash
# If using Git
git clone <repository-url>
cd go-beginners-toolkit

# Or download and extract the ZIP file
```

### 2. Navigate to Project Directory

```bash
cd go-beginners-toolkit
```

### 3. Initialize Go Module (if not already done)

```bash
go mod init go-beginners-toolkit
```

### 4. Run the Server

```bash
go run main.go
```

You should see:
```
Server starting on http://localhost:8080
Visit http://localhost:8080 to see Hello World
Visit http://localhost:8080/api/hello for JSON response
```

### 5. Test the Server

Open your browser and visit:
- **http://localhost:8080** - See "Hello World! Welcome to Go!"
- **http://localhost:8080/api/hello** - See JSON response
- **http://localhost:8080/player** - Access the Media Player

Or use curl:
```bash
# Windows PowerShell
Invoke-WebRequest http://localhost:8080
Invoke-WebRequest http://localhost:8080/api/hello

# macOS/Linux
curl http://localhost:8080
curl http://localhost:8080/api/hello
```

### 6. Play Media Files

1. Place your media files (MP3, MP4, etc.) in the `media` folder
2. Visit `http://localhost:8080/player`
3. Click on any file to play it
4. Or access files directly: `http://localhost:8080/media/yourfile.mp3`

## Build an Executable

To create a standalone executable:

```bash
# Build
go build -o server main.go

# Run
./server        # macOS/Linux
server.exe      # Windows
```

## Troubleshooting

### Port Already in Use?
Change the port in `main.go`:
```go
log.Fatal(http.ListenAndServe(":8081", nil))  // Changed from :8080
```

### Module Errors?
```bash
go mod tidy
```

### Still Having Issues?
Check the [Common Issues & Fixes](README.md#7-common-issues--fixes) section in the README.

## Next Steps

1. Read the full [README.md](README.md) for detailed documentation
2. Check out [AI_PROMPTS_JOURNAL.md](AI_PROMPTS_JOURNAL.md) to see how AI was used for learning
3. Experiment with the code - add new endpoints, modify responses
4. Explore the [References](README.md#8-references) section for more learning resources

Happy coding! 🚀

