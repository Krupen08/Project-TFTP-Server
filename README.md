# TFTP Server controlled by Vert.x

A TFTP server written in Go, controlled through a Java Vert.x HTTP API.
The features are modelled on the SolarWinds TFTP Server.

## How it works
curl -> Vert.x (Java) -> JSON over stdin/stdout -> Go TFTP server

## Features
- Upload and download (PUT and GET)
- Download-only or upload-only mode
- Configurable port, upload size limit, timeout and retries
- Transfer log with client IP and result
- Client IP allow list
- Blocks file names that escape the root folder
- Failed uploads don't damage existing files
- JWT-protected /start and /stop

## Run
1. Build the Go server: `go build -o tftp-server .`
2. Update the two paths in `GoProcess.java` to match your computer
3. Set the `JWT_SECRET` and `ADMIN_PASSWORD` environment variables
4. Run `Main` from the `control` folder
5. Get a token and start the server:

```
TOKEN=$(curl -s -H "X-Password: <your password>" http://localhost:8080/login)
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8080/start?port=6969"
```

6. Transfer a file: `tftp -m binary 127.0.0.1 6969 -c get notes.txt`

## What I learned
1. I learned to coordinate Vert.x and the Go TFTP engine over stdin/stdout subprocess pipes, because keeping structured protocol traffic on stdout and diagnostic logs on stderr prevents log lines from corrupting control messages.
2. I learned that uploads arrive as sequential chunk writes rather than one atomic blob, because a bounded wrapper can count bytes on each write and reject excess data before the file finishes.
3. I learned that interrupted WRQ uploads can leave incomplete or corrupted files at the final path, because writing straight to the destination exposes partial data before the transfer is verified.