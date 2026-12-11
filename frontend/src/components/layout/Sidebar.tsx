import { NavLink } from "react-router-dom";

export default function Sidebar() {
  return (
    <aside className="w-64 bg-slate-900 text-white">
      <div className="border-b border-slate-700 p-6">
        <h1 className="text-xl font-bold">ECC</h1>
        <p className="mt-1 text-sm text-slate-400">Engineering Command Center</p>
      </div>

      <nav className="p-4" aria-label="Main">
        <NavLink
          to="/"
          end
          className={({ isActive }) =>
            `block w-full rounded-lg px-4 py-3 text-left transition hover:bg-slate-800 ${
              isActive ? "bg-slate-800" : ""
            }`
          }
        >
          Dashboard
        </NavLink>
      </nav>
    </aside>
  );
}
