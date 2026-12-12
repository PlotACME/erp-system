import * as DropdownMenu from "@radix-ui/react-dropdown-menu";
import type { User } from "../lib/types";

interface HeaderProps {
  user: User;
  onLogout: () => void;
}

export function Header({ user, onLogout }: HeaderProps) {
  return (
    <header className="header">
      <div className="header__brand">
        <span className="header__mark">A</span>
        <span>ACME-ERP</span>
      </div>
      <DropdownMenu.Root>
        <DropdownMenu.Trigger asChild>
          <button className="btn">
            {user.name || user.username}
            <span className="badge" style={{ marginLeft: 8 }}>
              {user.role}
            </span>
          </button>
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content className="dropdown-content" align="end" sideOffset={6}>
            <div className="dropdown-item" style={{ cursor: "default" }}>
              <strong>{user.name}</strong>
              <div style={{ color: "var(--text-muted)" }}>@{user.username}</div>
            </div>
            <DropdownMenu.Separator className="dropdown-separator" />
            <DropdownMenu.Item className="dropdown-item" onSelect={onLogout}>
              Sign out
            </DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>
    </header>
  );
}
