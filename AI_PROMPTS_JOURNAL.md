# AI Prompt Journal - Learning Go with GenAI

This document contains a detailed record of all AI prompts used during the learning and development process for this Go beginners toolkit.

---

## Prompt 1: Initial Learning - HTTP Server Setup

**Prompt used:**
```
Give me a step-by-step guide to create a simple HTTP web server in Go that serves a Hello World message and a JSON API endpoint. Include code examples with comments explaining each part.
```

**Link to curriculum:** [ai.moringaschool.com - Go Web Development Basics]

**AI's response summary:**
The AI provided a comprehensive guide covering:
- Package structure and imports (`package main`, `net/http`, `encoding/json`)
- HTTP handler functions with proper signatures
- JSON encoding using structs and tags
- Server setup with `http.ListenAndServe`
- Route registration with `http.HandleFunc`
- Error handling with `log.Fatal`

**Key part of the response:**
> "In Go, HTTP handlers must have the signature `func(http.ResponseWriter, *http.Request)`. Use `http.HandleFunc` to register routes, and `http.ListenAndServe` to start the server. For JSON responses, define a struct with JSON tags and use `json.NewEncoder(w).Encode()`."

**Your evaluation:**
Extremely helpful for understanding Go's HTTP package and how to structure a basic web server. The inline comments made it easy to understand each component. The AI clarified the handler function signature which was initially confusing.

**Helpfulness Rating:** ⭐⭐⭐⭐⭐ (5/5)

---

## Prompt 2: Understanding Go Modules

**Prompt used:**
```
Explain Go modules and how to initialize a new Go project. What is go.mod and when do I need it?
```

**Link to curriculum:** [ai.moringaschool.com - Go Project Structure]

**AI's response summary:**
The AI explained:
- Go modules are the dependency management system introduced in Go 1.11
- `go mod init <module-name>` creates a new module
- `go.mod` file tracks module dependencies and Go version
- Modules are required for any Go project that uses external packages
- Difference between GOPATH and modules (modules are newer and preferred)

**Key part of the response:**
> "Go modules replace the old GOPATH workspace model. Every Go project should start with `go mod init`. The `go.mod` file declares the module path and Go version, and tracks dependencies automatically when you import packages."

**Your evaluation:**
Clarified the modern Go project structure. Understanding modules is essential for any real-world Go project. The AI helped distinguish between the old GOPATH system and the new module system.

**Helpfulness Rating:** ⭐⭐⭐⭐⭐ (5/5)

---

## Prompt 3: Troubleshooting Compilation Errors

**Prompt used:**
```
I'm getting 'package main is not in GOROOT' error when trying to run my Go program. How do I fix this?
```

**Link to curriculum:** [ai.moringaschool.com - Go Troubleshooting]

**AI's response summary:**
The AI identified common causes:
- Missing `go mod init` command
- Incorrect directory structure
- GOPATH/GOROOT misconfiguration
- Working outside of a module

**Solution provided:**
1. Navigate to project directory
2. Run `go mod init <module-name>`
3. Ensure `main.go` is in the same directory
4. Run `go run main.go`

**Key part of the response:**
> "This error typically occurs when Go can't find your module. Run `go mod init` in your project directory to create a module. Make sure you're running commands from the directory containing your `go.mod` file."

**Your evaluation:**
Quickly resolved the issue. The AI provided multiple potential causes and solutions, making debugging easier. This was a critical prompt that saved significant troubleshooting time.

**Helpfulness Rating:** ⭐⭐⭐⭐⭐ (5/5)

---

## Prompt 4: JSON Response Best Practices

**Prompt used:**
```
What's the best way to return JSON responses in Go HTTP handlers? Show me an example with proper error handling.
```

**Link to curriculum:** [ai.moringaschool.com - Go JSON Handling]

**AI's response summary:**
The AI demonstrated:
- Using `encoding/json` package
- Struct tags for JSON field names (`json:"field_name"`)
- Setting Content-Type headers properly
- Error handling with `json.NewEncoder`
- Best practices for JSON encoding

**Key part of the response:**
> "Always set the Content-Type header to 'application/json' before encoding. Use struct tags to control JSON field names. The `json.NewEncoder(w).Encode()` method is efficient and handles encoding errors. For better error handling, check the encoder's return value."

**Your evaluation:**
Improved code quality by showing proper JSON encoding patterns and error handling practices. The struct tags explanation was particularly helpful for understanding how to control JSON output.

**Helpfulness Rating:** ⭐⭐⭐⭐ (4/5)

---

## Prompt 5: Understanding Goroutines (Bonus Learning)

**Prompt used:**
```
Explain goroutines in Go with a simple example. How are they different from threads?
```

**Link to curriculum:** [ai.moringaschool.com - Go Concurrency]

**AI's response summary:**
The AI explained:
- Goroutines are lightweight threads managed by Go runtime
- Started with `go` keyword before function call
- More efficient than OS threads (can have millions)
- Managed by Go scheduler (M:N threading model)
- Example with concurrent HTTP requests

**Key part of the response:**
> "Goroutines are lightweight compared to OS threads. You can spawn thousands of goroutines efficiently. They're managed by the Go runtime scheduler which multiplexes them onto OS threads. Use `go` keyword to start a goroutine: `go myFunction()`"

**Your evaluation:**
Great introduction to Go's concurrency model. While not used in the basic example, it's valuable knowledge for future projects. The explanation of the M:N threading model was enlightening.

**Helpfulness Rating:** ⭐⭐⭐⭐ (4/5)

---

## Prompt 6: Port Configuration and Server Options

**Prompt used:**
```
How do I configure the port for a Go HTTP server? Can I make it configurable via environment variables?
```

**Link to curriculum:** [ai.moringaschool.com - Go Configuration]

**AI's response summary:**
The AI showed:
- Using `os.Getenv()` to read environment variables
- Default port fallback pattern
- Port configuration best practices
- Example with `PORT` environment variable

**Key part of the response:**
> "Use `os.Getenv("PORT")` to read from environment. Provide a default with: `port := os.Getenv("PORT"); if port == "" { port = "8080" }`. This follows 12-factor app principles for configuration."

**Your evaluation:**
Useful for production-ready code. While not included in the basic example, this knowledge is important for deploying Go applications.

**Helpfulness Rating:** ⭐⭐⭐⭐ (4/5)

---

## Prompt 7: Struct Tags and JSON Marshaling

**Prompt used:**
```
Why do my JSON fields appear with uppercase names? How do I control JSON field names in Go structs?
```

**Link to curriculum:** [ai.moringaschool.com - Go Struct Tags]

**AI's response summary:**
The AI explained:
- JSON field names default to struct field names
- Use struct tags to customize: `` `json:"field_name"` ``
- Options like `omitempty`, `-` for ignoring fields
- Capitalization rules for exported vs unexported fields

**Key part of the response:**
> "Struct tags control JSON encoding. Use backticks: `json:"field_name"`. Add `omitempty` to skip empty values: `json:"field_name,omitempty"`. Unexported (lowercase) fields are ignored by default."

**Your evaluation:**
Critical for understanding JSON encoding in Go. The struct tags concept was initially confusing, but the AI's explanation with examples made it clear.

**Helpfulness Rating:** ⭐⭐⭐⭐⭐ (5/5)

---

## Reflection on AI-Assisted Learning

### Productivity Improvements
- **Faster problem-solving**: AI provided immediate answers to specific questions
- **Learning acceleration**: Understood concepts faster than reading through documentation
- **Error resolution**: Quick fixes for compilation and runtime errors
- **Best practices**: Learned idiomatic Go patterns early

### Challenges Encountered
- **Information overload**: Sometimes responses were too detailed for simple questions
- **Context dependency**: Had to provide good context for accurate responses
- **Verification needed**: Still needed to test AI suggestions in actual code

### Key Learnings
1. **Specific prompts work better**: Vague questions get vague answers
2. **Iterative refinement**: Follow-up prompts helped clarify concepts
3. **Combine with documentation**: AI + official docs = best learning experience
4. **Test everything**: Always verify AI suggestions work in practice

### Overall Assessment
Using GenAI significantly accelerated the learning process. The ability to ask specific questions and get immediate, contextual answers made learning Go much more efficient than traditional methods. However, it's important to use AI as a learning aid alongside official documentation and practice, not as a replacement.

**Overall AI Helpfulness:** ⭐⭐⭐⭐⭐ (5/5)

---

## Tips for Effective AI Prompting

1. **Be specific**: "How do I create an HTTP handler?" vs "Explain Go HTTP"
2. **Include context**: Mention what you're trying to achieve
3. **Ask follow-ups**: Refine understanding with additional questions
4. **Request examples**: Ask for code examples, not just explanations
5. **Test suggestions**: Always verify AI responses work in your code

---

## Conclusion

This project demonstrates how GenAI can be a powerful tool for learning new technologies. By documenting the prompts and their effectiveness, we can see patterns in what works best for AI-assisted learning. The combination of structured prompts, AI responses, and hands-on practice created an effective learning experience.

