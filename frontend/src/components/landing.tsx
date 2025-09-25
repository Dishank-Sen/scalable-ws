import { useState } from "react";
import { useNavigate } from "react-router-dom";

export default function LandingPage() {
  const [username, setUsername] = useState("");
  const [roomId, setRoomId] = useState("");
  const navigate = useNavigate();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!username || !roomId) return;

    // navigate with query parameters
    navigate(`/joinRoom?roomId=${roomId}&name=${username}`);
  };

  return (
    <div className="flex items-center justify-center min-h-screen bg-gray-100">
        <form
            onSubmit={handleSubmit}
            className="bg-white p-8 rounded-2xl shadow-lg w-96 flex flex-col gap-5"
        >
            <h1 className="text-2xl font-bold text-center text-gray-700">
            Join a Chat Room
            </h1>

            <input
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            placeholder="Username"
            className="w-full px-4 py-3 border rounded-lg shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
            />

            <input
            value={roomId}
            onChange={(e) => setRoomId(e.target.value)}
            placeholder="Room ID"
            className="w-full px-4 py-3 border rounded-lg shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
            />

            <button
            type="submit"
            className="bg-blue-500 text-white font-semibold rounded-lg py-3 hover:bg-blue-600 transition-colors duration-200"
            >
            Join
            </button>
        </form>
    </div>

  );
}
