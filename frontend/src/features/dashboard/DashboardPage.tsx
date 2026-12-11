import { useEffect, useState } from "react";

import MetricCard from "@/components/ui/MetricCard";
import GitHubSection from "@/features/github/GitHubSection";
import { getDashboardSummary } from "@/services/dashboard.service";
import type { DashboardSummary } from "@/types/dashboard";

export default function DashboardPage() {
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    getDashboardSummary()
      .then(setSummary)
      .catch(() => setFailed(true));
  }, []);

  if (failed) {
    return (
      <p role="alert">
        Could not load the dashboard. Check that the backend is running, then
        refresh.
      </p>
    );
  }

  if (!summary) {
    return <p>Loading dashboard…</p>;
  }

  return (
    <div>
      <h1 className="mb-8 text-3xl font-bold">Dashboard</h1>

      <div className="grid gap-6 md:grid-cols-2 xl:grid-cols-4">
        <MetricCard sample title="Running Services" value={String(summary.runningServices)} />
        <MetricCard sample title="Deployments Today" value={String(summary.deploymentsToday)} />
        <MetricCard sample title="Active Alerts" value={String(summary.activeAlerts)} />
        <MetricCard sample title="Cloud Cost" value={`$${summary.cloudCost}`} />
      </div>

      <GitHubSection />
    </div>
  );
}
