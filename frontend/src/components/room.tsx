import { useEffect, useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";

interface ChatMessage {
  type: string;
  roomId: string;
  sender: string;
  message: string;
}

export default function ChatRoom() {
  const location = useLocation();
  const navigate = useNavigate();
  const query = new URLSearchParams(location.search);

  const roomId = query.get("roomId");
  const username = query.get("name");

  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (!roomId || !username) return;

    const ws = new WebSocket(
      `ws://localhost:3000/api/v1/joinRoom?roomId=${roomId}&name=${username}`
    );
    wsRef.current = ws;

    ws.onopen = () => console.log("Connected");

    ws.onmessage = (event) => {
      try {
        const msg: ChatMessage = JSON.parse(event.data);

        // Avoid adding duplicate of your own message if server broadcasts it
        if (msg.sender === username && msg.type === "chat") return;

        if (msg.sender && msg.message) {
          setMessages((prev) => [...prev, msg]);
        }
      } catch (err) {
        console.error("Failed to parse message:", err);
      }
    };

    ws.onclose = () => console.log("Disconnected");

    return () => ws.close();
  }, [roomId, username]);

  const sendMessage = (e: React.FormEvent) => {
    e.preventDefault();
    if (!input.trim() || !wsRef.current || !roomId || !username) return;

    const msgObj: ChatMessage = {
      type: "chat",
      roomId,
      sender: username,
      message: input,
    };

    // Send to server
    wsRef.current.send(JSON.stringify(msgObj));
    // Add locally immediately
    setMessages((prev) => [...prev, msgObj]);
    setInput("");
  };

  const leaveRoom = () => {
    if (!wsRef.current || !roomId || !username) return;

    const exitMsg: ChatMessage = {
      type: "exit-room",
      roomId,
      sender: username,
      message: `${username} has left the room`,
    };

    wsRef.current.send(JSON.stringify(exitMsg));
    wsRef.current.close();
    navigate("/"); // redirect to homepage or chat list
  };

  return (
    <div className="flex flex-col h-screen">
      <header className="bg-blue-600 text-white p-4 text-lg font-bold flex justify-between items-center">
        <span>
          Room: {roomId} | User: {username}
        </span>
        <button
          onClick={leaveRoom}
          className="bg-red-500 hover:bg-red-600 text-white rounded-lg px-4 py-1"
        >
          Leave Room
        </button>
      </header>

      <main className="flex-1 overflow-y-auto p-4 bg-gray-100 flex flex-col gap-2">
        {messages.map((msg, idx) => (
          <div
            key={idx}
            className={`p-2 rounded max-w-xs ${
              msg.sender === username ? "bg-blue-200 self-end" : "bg-gray-300 self-start"
            }`}
          >
            <strong>{msg.sender}: </strong>
            <span>{msg.message}</span>
          </div>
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
