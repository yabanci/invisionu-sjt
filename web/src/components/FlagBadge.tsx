interface Props {
  severity: 'low' | 'medium' | 'high';
  note: string;
}

const COLORS: Record<string, string> = {
  low: 'border-amber-200 bg-amber-50 text-amber-700',
  medium: 'border-orange-200 bg-orange-50 text-orange-700',
  high: 'border-red-200 bg-red-50 text-red-700',
};

export function FlagBadge({ severity, note }: Props) {
  return (
    <div className={`rounded-xl border px-4 py-3 text-sm flex items-start gap-3 ${COLORS[severity]}`}>
      <span className="font-semibold uppercase text-xs mt-0.5">{severity}</span>
      <span>{note}</span>
    </div>
  );
}
