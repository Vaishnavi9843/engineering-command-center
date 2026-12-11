import { useEffect, useState } from "react";

import Card from "@/components/ui/Card";
import { api } from "@/lib/api";

interface GitHubSummary {
  repo: string;
  openPullRequests: number;
  recentCommits: { sha: string; message: string }[];
}

const fetchSummary = () =>
  api.get<GitHubSummary>("/github/summary", { timeout: 10000 }).then((res) => res.data);

export default function GitHubSection() {
  const [data, setData] = useState<GitHubSummary | null>(null);
  const [failed, setFailed] = useState(false);
  const [loading, setLoading] = useState(true);
  const [fetchedAt, setFetchedAt] = useState<Date | null>(null);

  const refresh = () => {
    setLoading(true);
    fetchSummary()
      .then(onLoaded)
      .catch(() => setFailed(true))
      .finally(() => setLoading(false));
  };

  const onLoaded = (summary: GitHubSummary) => {
    setData(summary);
    setFetchedAt(new Date());
    setFailed(false);
  };

  useEffect(() => {
    fetchSummary()
      .then((summary) => {
        setData(summary);
        setFetchedAt(new Date());
        setFailed(false);
      })
      .catch(() => setFailed(true))
      .finally(() => setLoading(false));
  }, []);

  if (!data) {
    return failed ? (
      <div role="alert" className="mt-8">
        <p>Could not load GitHub data. Try again in a few minutes.</p>
        <button className="mt-2 underline" onClick={refresh}>
          Retry
        </button>
      </div>
    ) : (
      <p className="mt-8">Loading GitHub data…</p>
    );
  }

  return (
    <Card className="mt-8">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-xl font-semibold">{data.repo}</h2>
          <p className="mt-1 text-slate-500">Open pull requests: {data.openPullRequests}</p>
        </div>
        <button
          className="rounded-lg border border-slate-300 px-3 py-1.5 text-sm hover:bg-slate-50 disabled:opacity-50"
          onClick={refresh}
          disabled={loading}
        >
          {loading ? "Refreshing…" : "Refresh"}
        </button>
      </div>

      {failed && (
        <p role="alert" className="mt-3 text-sm text-red-700">
          Refresh failed. Showing the last data received.
        </p>
      )}

      <ul className="mt-4 space-y-2">
        {data.recentCommits.map((commit) => (
          <li key={commit.sha}>
            <code className="mr-3 text-slate-500">{commit.sha.slice(0, 7)}</code>
            {commit.message}
          </li>
        ))}
      </ul>

      <p className="mt-4 text-xs text-slate-500">
        Live GitHub data, cached by the server for up to 5 minutes.
        {fetchedAt && ` Loaded at ${fetchedAt.toLocaleTimeString()}.`}
      </p>
    </Card>
  );
}
