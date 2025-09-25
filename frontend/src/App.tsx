import {Route, Routes} from "react-router-dom"
import LandingPage from "./components/landing"
import ChatRoom from "./components/room"

function App() {
  return (
    <>
      <Routes>
        <Route path="/" element={<LandingPage/>}/>
        <Route path="/joinRoom" element={<ChatRoom />}/>
      </Routes>
    </>
  )
}

export default App
