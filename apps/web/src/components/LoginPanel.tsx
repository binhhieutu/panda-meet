import type { FormEvent } from "react";
import { LogIn } from "lucide-react";

type LoginPanelProps = {
  workspaceId: string;
  email: string;
  password: string;
  error: string;
  onWorkspaceIdChange: (value: string) => void;
  onEmailChange: (value: string) => void;
  onPasswordChange: (value: string) => void;
  onSubmit: (event: FormEvent<HTMLFormElement>) => void;
};

export function LoginPanel({
  workspaceId,
  email,
  password,
  error,
  onWorkspaceIdChange,
  onEmailChange,
  onPasswordChange,
  onSubmit,
}: LoginPanelProps) {
  return (
    <main className="login-shell">
      <form className="login-panel" onSubmit={onSubmit}>
        <div className="brand-row">
          <div className="brand-mark">PM</div>
          <div>
            <h1>Panda Meet</h1>
            <span>Workspace demo</span>
          </div>
        </div>
        <label>
          Workspace
          <input value={workspaceId} onChange={(event) => onWorkspaceIdChange(event.target.value)} />
        </label>
        <label>
          Email
          <input value={email} onChange={(event) => onEmailChange(event.target.value)} />
        </label>
        <label>
          Password
          <input type="password" value={password} onChange={(event) => onPasswordChange(event.target.value)} />
        </label>
        <button className="primary" type="submit">
          <LogIn size={18} /> Login
        </button>
        {error && <p className="error-line">{error}</p>}
      </form>
    </main>
  );
}
