# Media Files Directory

Place your media files in this directory to play them through the Go web server.

## Supported Formats

### Audio:
- MP3 (`.mp3`)
- WAV (`.wav`)
- OGG (`.ogg`)

### Video:
- MP4 (`.mp4`)
- WebM (`.webm`)
- AVI (`.avi`)
- MOV (`.mov`)

### Images:
- JPEG (`.jpg`, `.jpeg`)
- PNG (`.png`)
- GIF (`.gif`)

## How to Use

1. Copy your media files into this `media` folder
2. Start the server: `go run main.go`
3. Visit `http://localhost:8080/player` to see the media player
4. Click on any file to play it
5. Or access files directly: `http://localhost:8080/media/yourfile.mp3`

## Example

If you have a file named `song.mp3`:
- Place it in this `media` folder
- Access it at: `http://localhost:8080/media/song.mp3`
- Or use the player interface at: `http://localhost:8080/player`

## Note

This directory is gitignored by default. Add your media files after cloning the repository.

