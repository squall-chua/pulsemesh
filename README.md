# PulseMesh — Full-Mesh WebRTC

PulseMesh is a high-performance, premium WebRTC platform featuring a **full-mesh topology**. It provides an immersive, low-latency collaboration environment where every peer connects directly to every other peer, ensuring that media (Video/Audio) and data (Chat) remain private and efficient.

## 🏗️ Architecture

PulseMesh follows a **Signaling-mediated P2P Mesh** architecture. While the Go server handles signaling and room management, all intensive media and data traffic is distributed directly between participant browsers.

### System Diagram

```mermaid
graph TD
    subgraph "Signaling Layer (Hub)"
        S[Go Signaling Server]
        DB[(SQL DB / GORM)]
    end

    subgraph "Peer Layer (Mesh)"
        PA[Nuxt Client A]
        PB[Nuxt Client B]
        PC[Nuxt Client C]
    end

    S <--> DB
    PA <-->|WebSocket| S
    PB <-->|WebSocket| S
    PC <-->|WebSocket| S

    PA <-.->|WebRTC P2P| PB
    PB <-.->|WebRTC P2P| PC
    PC <-.->|WebRTC P2P| PA
```

### Full-Mesh Handshake Flow

The following sequence illustrates a new peer (B) establishing direct mesh links with an existing peer (A) after gaining room access.

```mermaid
sequenceDiagram
    participant A as Peer A (Existing)
    participant S as Signaling Server
    participant B as Peer B (Joiner)

    B->>S: WebSocket Connect
    B->>S: { type: "join", roomId: "..." }
    
    Note over A,B: Access Control
    S->>A: { type: "join-request", from: B }
    A->>S: { type: "join-approved", to: B }
    S->>B: { type: "join-approved" }

    S->>B: { type: "room-state", peers: [A] }
    
    Note over A,B: Mesh Negotiation (P2P Relay)
    A->>S: { type: "offer", to: B, payload: SDP }
    S->>B: { type: "offer", from: A, payload: SDP }
    B->>S: { type: "answer", to: A, payload: SDP }
    S->>A: { type: "answer", from: B, payload: SDP }
    
    A-->>B: ICE Candidates (Trickle)
    B-->>A: ICE Candidates (Trickle)
    
    Note over A,B: P2P Mesh Established
```

## 🛠️ Tech Stack

### Backend (Go Signaling Server)

- **Runtime**: Go 1.25+
- **Framework**: Gin (REST + WebSockets)
- **Persistence**: **GORM** (Supports SQLite, PostgreSQL, MySQL)
- **Auth**: JWT-based session security
- **Concurrency**: High-performance thread-safe Hub architecture

### Frontend (Nuxt 4 Client)

- **Framework**: Nuxt 4 (Vue 3)
- **Design System**: **PulseVibe UI** (Custom Glassmorphism, DM Sans Typography)
- **State**: Pinia (Reactive Peer Management)
- **Responsiveness**: Mobile-first grid architecture with retractable sidebars
- **WebRTC**: Native browser APIs with STUN/ICE trickle support

## 📡 Key Features

### 💾 Persistent Workspaces

PulseMesh now supports persistent room management. Room metadata, including access lists and creator details, are stored in a SQL backend (SQLite by default), allowing workspaces to persist across server restarts.

### 🎨 Immersive Design

- **Retractable Chat**: A smooth, sliding side panel for desktop and a full-screen drawer for mobile.
- **Dynamic Peer Grid**: Intelligently scales from single-view to high-density grids.
- **Floating Controls**: Minimalist, high-performance control bar for media management.
- **Approval Workflow**: Integrated modal system for workspace owners to manage access requests in real-time.

### 🔒 Secure P2P Data

Chat messages never touch the server. They are transmitted as encrypted JSON payloads directly over `RTCDataChannel`.

## 🚀 Getting Started

### Prerequisites

- Go 1.25+
- Node.js 22+

### Configuration

The server can be configured via environment variables:

- `DB_TYPE`: `sqlite` (default) or `postgres`
- `DB_DSN`: `pulsemesh.db` (default) or connection string
- `JWT_SECRET`: Secret key for session tokens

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
