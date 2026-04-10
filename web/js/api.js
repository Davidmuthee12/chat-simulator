export class ChatAPI {
  #ws = null;

  connect({ name, room, onMessage, onStatus }) {
    this.disconnect();

    const params = new URLSearchParams({ name, room });
    const protocol = window.location.protocol === "https:" ? "wss" : "ws";
    this.#ws = new WebSocket(
      `${protocol}://${window.location.host}/ws?${params.toString()}`,
    );

    this.#ws.onopen = () => onStatus("Connected");
    this.#ws.onclose = () => onStatus("Disconnected");
    this.#ws.onerror = () => onStatus("Error");

    this.#ws.onmessage = (event) => {
      try {
        onMessage(JSON.parse(event.data));
      } catch {
        onMessage({
          sender: "system",
          text: event.data,
          time: new Date().toISOString(),
        });
      }
    };
  }

  send({ text, target }) {
    if (!this.#ws || this.#ws.readyState !== WebSocket.OPEN) {
      return;
    }

    this.#ws.send(JSON.stringify({ text, target }));
  }

  disconnect() {
    if (this.#ws) {
      this.#ws.close();
      this.#ws = null;
    }
  }
}

export async function fetchRooms() {
  const response = await fetch("/api/rooms");
  if (!response.ok) {
    return ["general"];
  }

  const payload = await response.json();
  return Array.isArray(payload.rooms) && payload.rooms.length > 0
    ? payload.rooms
    : ["general"];
}
