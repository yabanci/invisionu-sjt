interface Props {
  severity: 'low' | 'medium' | 'high';
  note: string;
}

const COLORS: Record<string, string> = {
  low: 'border-yellow-600 bg-yellow-900/30 text-yellow-300',
  medium: 'border-orange-600 bg-orange-900/30 text-orange-300',
  high: 'border-red-600 bg-red-900/30 text-red-300',
};

export function FlagBadge({ severity, note }: Props) {
  return (
    <div className={`rounded-lg border px-4 py-3 text-sm flex items-start gap-3 ${COLORS[severity]}`}>
      <span className="font-semibold uppercase text-xs mt-0.5">{severity}</span>
      <span>{note}</span>
    </div>
  );
}
