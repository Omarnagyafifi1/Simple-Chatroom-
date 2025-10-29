
# 💬 Simple Chatroom

This project is a simple chatroom implemented using **Go RPC** as part of the Distributed Systems course.

---

## 🧠 Project Description

- The **Server** runs on port `1234` and keeps all messages in a list.  
- Each **Client** connects to the server via RPC.  
- When a message is sent, the server updates the chat history and returns it to the client.  
- The chat continues until a user types `"exit"`.  
- The system demonstrates **client-server communication** using **Remote Procedure Calls (RPC)** in Go.

---

## 🏃‍♂️ How to Run

### 1️⃣ Run the Server:
```bash
go run server.go
````

### 2️⃣ Run the Client (in a new terminal):

```bash
go run client.go
```

### 3️⃣ Example Output:

```
----- Chat Room -----
Omar: hi
Nagy: hi
```

---

## 🎥 Project Demo

Watch the recorded video of the running application here:
🔗 [Google Drive Video Link](https://drive.google.com/drive/u/2/folders/10Qa7_0up7hXVJbG6WIjEJuUKssCHCET7)

---

## ✍️ Documentation Summary

* Implemented using Go’s `net/rpc` package.
* Handles message broadcasting and history retrieval.
* Graceful client exit using `"exit"` command.
* Demonstrates distributed communication principles.

---

✅ **Submitted by:** Omar Nagy Afifi


