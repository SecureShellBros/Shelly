import React, { useState } from "react";
import "./TerminalLogin.css";

function TerminalLogin() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [ip, setIp] = useState("");

  const handleSubmit = (e) => {
    e.preventDefault();
    sessionStorage.setItem("ip", ip);

    const ws = new WebSocket(`ws://${ip}:4000/terminal`);

    ws.onopen = () => {
      console.log("Connected to server");
      // send password as first message for auth
      ws.send(password);
    };

    ws.onmessage = (event) => {
      console.log("From server:", event.data);
    };

    ws.onclose = () => {
      console.log("Connection closed");
    };

    ws.onerror = (err) => {
      console.error("WebSocket error:", err);
    };
  };

  return (
    <div className="loginWrapper">
      <div className="loginScreen">
        <h1 className="loginTitle">Peak Terminal</h1>
        <form className="loginForm" onSubmit={handleSubmit}>
          <label htmlFor="loginIp">Login IP</label>
          <input
            id="loginIp"
            type="text"
            placeholder="Enter IP address"
            value={ip}
            onChange={(e) => setIp(e.target.value)}
            required
          />
          <label htmlFor="username">Username</label>
          <input
            id="username"
            type="text"
            placeholder="Enter Username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
          />
          <label htmlFor="password">Password</label>
          <input
            id="password"
            type="password"
            placeholder="Enter Password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <button type="submit">Login</button>
        </form>
      </div>
    </div>
  );
}

export default TerminalLogin;
