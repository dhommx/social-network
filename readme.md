# 📍 Project Milestones — Social Network

## Phase 0 — Project Setup

**Goal:** Prepare the base structure and tools.

* Create Git repository
* Setup backend Go server
* Setup SQLite database connection
* Create migrations system
* Setup Svelte frontend with Vite
* Configure basic project folders
* Verify backend ↔ frontend communication

✅ **Deliverable:**
Basic project runs locally with empty pages and working server.

---

## Phase 1 — Authentication System

**Goal:** Implement full login system.

### Backend

* Users table
* Sessions table
* Registration endpoint
* Login endpoint
* Logout endpoint
* Session cookies handling
* Password hashing (bcrypt)

### Frontend

* Register page
* Login page
* Profile page
* API connection helper

✅ **Deliverable:**
Users can register, login, stay logged in, and logout.

---

## Phase 2 — Profiles & Followers

**Goal:** Build social connections.

### Backend

* Follow requests system
* Accept/decline follow
* Public/private profiles
* Fetch followers & following

### Frontend

* User profile page
* Follow/unfollow buttons
* Followers list UI

✅ **Deliverable:**
Users can follow others and manage privacy.

---

## Phase 3 — Posts & Feed

**Goal:** Core social media functionality.

### Backend

* Posts table
* Comments system
* Post privacy levels:

  * Public
  * Followers-only
  * Selected users
* Image upload support

### Frontend

* Create post UI
* Feed page
* Display posts
* Comment section

✅ **Deliverable:**
Users can create posts and see feeds.

---

## Phase 4 — Groups System

**Goal:** Community features.

### Backend

* Groups table
* Invitations & join requests
* Group membership roles
* Group posts
* Group events system

### Frontend

* Groups browsing page
* Create group UI
* Join/Invite system
* Group feed

✅ **Deliverable:**
Users can create and interact in groups.

---

## Phase 5 — Real-Time Chat (WebSockets)

**Goal:** Instant messaging.

### Backend

* WebSocket server
* Private messaging
* Group chat support
* Message storage

### Frontend

* Chat UI
* Real-time message updates
* Emoji support

✅ **Deliverable:**
Users can send live messages.

---

## Phase 6 — Notifications System

**Goal:** User engagement features.

### Backend

* Notifications table
* Trigger events:

  * Follow requests
  * Group invites
  * Event creation
  * Messages

### Frontend

* Notification bell UI
* Real-time updates

✅ **Deliverable:**
Users receive system notifications.

---

## Phase 7 — Docker & Deployment

**Goal:** Make project production-ready.

* Dockerfile for backend
* Dockerfile for frontend
* Docker Compose setup
* Environment configuration
* Port exposure

✅ **Deliverable:**
Project runs fully inside Docker containers.

---

## 🎯 Final Deliverable

A fully functional **Facebook-like social network** with:

* Authentication
* Profiles
* Followers
* Posts
* Groups
* Chat
* Notifications
* Dockerized deployment

---
