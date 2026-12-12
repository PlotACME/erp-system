import { useState } from "react";
import * as Label from "@radix-ui/react-label";
import * as api from "../lib/api";
import type { User } from "../lib/types";

interface LoginPageProps {
  onAuthenticated: (token: string, user: User) => void;
}

export function LoginPage({ onAuthenticated }: LoginPageProps) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      if (mode === "login") {
        const { token, user } = await api.login(username.trim(), password);
        onAuthenticated(token, user);
      } else {
        const user = await api.register(username.trim(), password, name.trim());
        const { token } = await api.login(username.trim(), password);
        onAuthenticated(token, user);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Authentication failed.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="login-screen">
      <div className="login-card">
        <h1>ACME-ERP</h1>
        <p className="login-hint">
          {mode === "login" ? "Sign in to manage products." : "Create an account."}
        </p>
        {error && <div className="error-banner">{error}</div>}
        <form onSubmit={submit}>
          <div className="field">
            <Label.Root htmlFor="username">Username</Label.Root>
            <input
              id="username"
              className="input"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="username"
              autoFocus
            />
          </div>
          <div className="field">
            <Label.Root htmlFor="password">Password</Label.Root>
            <input
              id="password"
              className="input"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete={mode === "login" ? "current-password" : "new-password"}
            />
          </div>
          {mode === "register" && (
            <div className="field">
              <Label.Root htmlFor="name">Full name</Label.Root>
              <input
                id="name"
                className="input"
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
            </div>
          )}
          <button type="submit" className="btn btn--primary" style={{ width: "100%" }} disabled={busy}>
            {busy ? "Please wait…" : mode === "login" ? "Sign in" : "Create account"}
          </button>
        </form>
        <p style={{ textAlign: "center", marginTop: 16, color: "var(--text-muted)" }}>
          {mode === "login" ? (
            <>
              Demo account: <strong>manager</strong> / <strong>acme123</strong>
              <br />
              No account?{" "}
              <button className="btn btn--ghost" onClick={() => setMode("register")}>
                Register
              </button>
            </>
          ) : (
            <>
              Already have an account?{" "}
              <button className="btn btn--ghost" onClick={() => setMode("login")}>
                Sign in
              </button>
            </>
          )}
        </p>
      </div>
    </div>
  );
}
