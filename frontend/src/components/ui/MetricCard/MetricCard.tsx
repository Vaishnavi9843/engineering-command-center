import Card from "@/components/ui/Card";

interface MetricCardProps {
  title: string;
  value: string;
  sample?: boolean;
}

export default function MetricCard({ title, value, sample = false }: MetricCardProps) {
  return (
    <Card>
      <p className="text-sm text-slate-500">{title}</p>
      <h2 className="mt-2 text-3xl font-bold">{value}</h2>
      {sample && (
        <span className="mt-3 inline-block rounded bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800">
          Sample data
        </span>
      )}
    </Card>
  );
}
