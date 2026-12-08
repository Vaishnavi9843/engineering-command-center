import { useEffect, useState } from "react";

import Card from "@/components/ui/Card";
import { api } from "@/lib/api";

interface GitHubSummary {
  repo: string;
  openPullRequests: number;
  recentCommits: { sha: string; message: string }[];
}

export default function GitHubSection() {
  const [data, setData] = useState<GitHubSummary | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    api
      .get<GitHubSummary>("/github/summary", { timeout: 10000 })
      .then((res) => setData(res.data))
      .catch(() => setFailed(true));
  }, []);

  if (failed) {
    return <p role="alert" className="mt-8">Could not load GitHub data. Try again in a few minutes.</p>;
  }
  if (!data) {
    return <p className="mt-8">Loading GitHub data…</p>;
  }

  return (
    <Card className="mt-8">
      <h2 className="text-xl font-semibold">{data.repo}</h2>
      <p className="mt-1 text-slate-500">Open pull requests: {data.openPullRequests}</p>
      <ul className="mt-4 space-y-2">
        {data.recentCommits.map((commit) => (
          <li key={commit.sha}>
            <code className="mr-3 text-slate-500">{commit.sha.slice(0, 7)}</code>
            {commit.message}
          </li>
        ))}
      </ul>
    </Card>
  );
}
