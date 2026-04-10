import { ChatAPI, fetchRooms } from "./api.js";

const api = new ChatAPI();
const statusEl = document.getElementById("status");
const messagesEl = document.getElementById("messages");
const roomEl = document.getElementById("room");
const nameEl = document.getElementById("name");
const textEl = document.getElementById("text");
const targetEl = document.getElementById("target");
const connectBtn = document.getElementById("connect");
const composerEl = document.getElementById("composer");

function setStatus(value) {
  statusEl.textContent = value;
}

function renderMessage(msg) {
  const item = document.createElement("article");
  item.className = "message";

  const time = msg.time ? new Date(msg.time) : new Date();
  const target = msg.target ? ` -> ${msg.target}` : "";
  const sender = msg.sender || "unknown";

  item.innerHTML = `
    <header>
      <strong>${sender}</strong>
      <span>${time.toLocaleTimeString()}${target}</span>
    </header>
    <p>${msg.text || ""}</p>
  `;

  messagesEl.appendChild(item);
  messagesEl.scrollTop = messagesEl.scrollHeight;
}

async function loadRooms() {
  const rooms = await fetchRooms();
  roomEl.innerHTML = "";

  for (const room of rooms.sort()) {
    const option = document.createElement("option");
    option.value = room;
    option.textContent = room;
    roomEl.appendChild(option);
  }
}

connectBtn.addEventListener("click", () => {
  const name = nameEl.value.trim() || "Guest";
  const room = roomEl.value;

  api.connect({
    name,
    room,
    onStatus: setStatus,
    onMessage: renderMessage,
  });
});

composerEl.addEventListener("submit", (event) => {
  event.preventDefault();
  const text = textEl.value.trim();
  if (!text) {
    return;
  }

  const target = targetEl.value.trim();
  api.send({ text, target });
  textEl.value = "";
});

setStatus("Disconnected");
loadRooms();
