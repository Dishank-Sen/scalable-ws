import { useEffect, useRef, useState } from "react";
import { useLocation } from "react-router-dom";

export default function ChatRoom() {
  const location = useLocation();
  const query = new URLSearchParams(location.search);

  const roomId = query.get("roomId");
  const username = query.get("name");
  
  const [messages, setMessages] = useState<string[]>([]);
  const [input, setInput] = useState("");
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    console.log("inside  use effect")
    if (!roomId || !username) return;

    const ws = new WebSocket(`ws://localhost:3000/api/v1/joinRoom?roomId=${roomId}&name=${username}`);
    console.log(ws)
    wsRef.current = ws;

    ws.onopen = () => console.log("Connected");
    ws.onmessage = (event) => setMessages((prev) => [...prev, event.data]);
    ws.onclose = () => console.log("Disconnected");

    return () => ws.close();
  }, [roomId, username]);

  const sendMessage = (e: React.FormEvent) => {
    e.preventDefault();
    if (!input.trim() || !wsRef.current) return;

    wsRef.current.send(input);
    setMessages((prev) => [...prev, `${username}: ${input}`]);
    setInput("");
  };

  return (
    <div className="flex flex-col h-screen">
      <header className="bg-blue-600 text-white p-4 text-lg font-bold">
        Room: {roomId} | User: {username}
      </header>

      <main className="flex-1 overflow-y-auto p-4 bg-gray-100">
        {messages.map((msg, idx) => (
          <div key={idx} className="mb-2">{msg}</div>
        ))}
      </main>

      <form onSubmit={sendMessage} className="flex border-t p-2 bg-white gap-2">
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          className="flex-1 border rounded-lg px-3 py-2"
          placeholder="Type a message..."
        />
        <button type="submit" className="bg-blue-500 text-white rounded-lg px-4 hover:bg-blue-600">
          Send
        </button>
      </form>
    </div>
  );
}
