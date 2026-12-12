import type { ReactNode } from "react";
import { Header } from "./Header";
import { Sidebar } from "./Sidebar";
import type { Page, User } from "../lib/types";

interface LayoutProps {
  user: User;
  active: Page;
  onNavigate: (page: Page) => void;
  onLogout: () => void;
  children: ReactNode;
}

export function Layout({ user, active, onNavigate, onLogout, children }: LayoutProps) {
  return (
    <>
      <Header user={user} onLogout={onLogout} />
      <div className="layout">
        <Sidebar active={active} onNavigate={onNavigate} />
        <main className="body">{children}</main>
      </div>
    </>
  );
}
