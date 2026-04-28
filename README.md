# PulseMesh — Full-Mesh WebRTC

PulseMesh is a robust, small-scale WebRTC implementation featuring a full-mesh topology. Every peer connects directly to every other peer, ensuring low latency and privacy for media exchange.

## 🏗️ Architecture

PulseMesh uses a **Signaling-mediated Full-Mesh** architecture. The signaling server (Go) orchestrates the connection process, while media (Video/Audio) and Data (Chat) flow directly between peers once the handshake is established.

### System Diagram

```mermaid
graph TD
    subgraph "Signaling Layer (Hub)"
        S[Go Signaling Server]
    end

    subgraph "Peer Layer (Mesh)"
        PA[Nuxt Client A]
        PB[Nuxt Client B]
        PC[Nuxt Client C]
    end

    PA <-->|WebSocket| S
    PB <-->|WebSocket| S
    PC <-->|WebSocket| S

    PA <-.->|WebRTC P2P| PB
    PB <-.->|WebRTC P2P| PC
    PC <-.->|WebRTC P2P| PA
```

### Full-Mesh Handshake Flow

The following sequence diagram illustrates how a new peer (B) establishes a direct mesh connection with an existing peer (A).

```mermaid
sequenceDiagram
    participant A as Peer A (Existing)
    participant S as Signaling Server
    participant B as Peer B (Joiner)

    B->>S: WebSocket Connect
    B->>S: { type: "join", roomId: "..." }
    
    Note over A,B: If B is anonymous
    S->>A: { type: "join-request", from: B }
    A->>S: { type: "join-approved", to: B }
    S->>B: { type: "join-approved" }

    S->>B: { type: "room-state", peers: [A] }
    
    Note over A,B: Mesh Negotiation
    A->>S: { type: "offer", to: B, payload: SDP }
    S->>B: { type: "offer", from: A, payload: SDP }
    B->>S: { type: "answer", to: A, payload: SDP }
    S->>A: { type: "answer", from: B, payload: SDP }
    
    A-->>B: ICE Candidates (Trickle)
    B-->>A: ICE Candidates (Trickle)
    
    Note over A,B: P2P Connection Established
```

## 🛠️ Tech Stack

### Backend (Go Signaling Server)

- **Runtime**: Go 1.25+
- **Router**: Gin (REST API for room listing and creation)
- **WebSockets**: Gorilla WebSocket (Real-time signaling relay)
- **Auth**: JWT (Session-based identity)
- **State**: Thread-safe in-memory Hub (No database required)

### Frontend (Nuxt 4 Client)

- **Framework**: Nuxt 4 (with Vue 3)
- **State**: Pinia (Reactive WebRTC peer and stream management)
- **Utilities**: VueUse (Local media management)
- **Styling**: Vanilla CSS (Premium dark design system)
- **WebRTC**: Native browser APIs with STUN (Google)

## 📡 Protocols & Messaging

### Signaling Types

| Message Type | Direction | Description |
|--------------|-----------|-------------|
| `join-request` | Client -> Server | Anonymous peer requests entry approval |
| `join-approved` | Server -> Client | Approval message for anonymous joins |
| `peer-joined` | Server -> Client | Broadcast to notify room of a new member |
| `offer` | P2P (Relay) | WebRTC SDP Offer |
| `answer` | P2P (Relay) | WebRTC SDP Answer |
| `ice-candidate` | P2P (Relay) | ICE Candidate for NAT traversal |
| `room-state` | Server -> Client | Initial list of peers for the full-mesh |

### P2P Data Channel

PulseMesh chat messages **never touch the server**. They are transmitted as JSON payloads over `RTCDataChannel` with the following schema:

```json
{
  "username": "developer",
  "text": "Hello mesh!",
  "timestamp": 1678901234
}
```

## 🚀 Getting Started

### Prerequisites

- Go 1.25+
- Node.js 20+

### Manual Setup

1. **Signaling Server**

   ```bash
   cd server
   go run cmd/main.go
   ```

2. **Web Client**

   ```bash
   cd client
   npm install
   npm run dev
   ```

## 📜 License

MIT
