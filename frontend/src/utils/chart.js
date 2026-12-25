const NICE_STEPS = [1, 2, 2.5, 5, 10];

// Whole-number axis ticks from zero to at least `max`, about `count` steps apart.
export function axisTicks(max, count = 4) {
  if (max <= 0) return [0, 1];
  const rough = max / count;
  const magnitude = 10 ** Math.floor(Math.log10(rough));
  const step = Math.max(1, Math.ceil(NICE_STEPS.find((nice) => nice * magnitude >= rough) * magnitude));
  return Array.from({ length: Math.ceil(max / step) + 1 }, (_, index) => index * step);
}
