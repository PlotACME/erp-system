import { useEffect, useState } from "react";
import * as api from "../lib/api";

export function OrdersPage() {
  const [count, setCount] = useState<number | null>(null);

  useEffect(() => {
    api
      .listOrders()
      .then((orders) => setCount(orders.length))
      .catch(() => setCount(0));
  }, []);

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Orders</h1>
          <p className="page-subtitle">Customer and production orders.</p>
        </div>
      </div>
      <div className="empty-state">
        {count === null ? "Loading…" : "No orders yet — the model defines no order data object for ERP v1."}
      </div>
    </div>
  );
}
