import type { Page } from "../lib/types";

interface SidebarProps {
  active: Page;
  onNavigate: (page: Page) => void;
}

const items: { key: Page; label: string; icon: string }[] = [
  { key: "products", label: "Products", icon: "▦" },
  { key: "categories", label: "Categories", icon: "▤" },
  { key: "orders", label: "Orders", icon: "⇶" },
];

export function Sidebar({ active, onNavigate }: SidebarProps) {
  return (
    <aside className="sidebar">
      <nav className="sidebar__nav">
        {items.map((item) => (
          <button
            key={item.key}
            className={`nav-item${active === item.key ? " nav-item--active" : ""}`}
            onClick={() => onNavigate(item.key)}
          >
            <span aria-hidden>{item.icon}</span>
            {item.label}
          </button>
        ))}
      </nav>
    </aside>
  );
}
