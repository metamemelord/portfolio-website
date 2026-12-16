export const CYCLE_MINUTES = 1440;
export const CYCLE_START_MINUTE = 5 * 60; // 05:00 local time = 0% (left edge)

// Smooth continuous 24h background progression starting at 05:00 (0..1440):
// 05:00 (0)    -> Dawn / Sunrise (cool fresh morning mist)
// 09:00 (240)  -> Fresh Morning
// 12:30 (450)  -> Light Afternoon (warm sunlit ivory)
// 16:00 (660)  -> Golden Afternoon (soft warm sand)
// 17:15 (735)  -> Warm Golden Hour (peach-apricot glow)
// 17:50 (770)  -> Sunset Terracotta (warm sunset)
// 18:15 (795)  -> Dusk Rose-Plum (luminance crossover)
// 18:45 (825)  -> Rich Twilight Plum
// 19:30 (870)  -> Deep Evening Indigo
// 21:00 (960)  -> Starry Night
// 04:59 (1439) -> Deep Midnight
const THEME_STOPS = [
  {
    at: 0,
    bg: [243, 249, 253],
    celestialCore: [255, 198, 108],
    celestialGlow: [255, 148, 114, 0.78],
    orbBg: [34, 47, 74]
  },
  {
    at: 240,
    bg: [247, 251, 254],
    celestialCore: [255, 218, 86],
    celestialGlow: [255, 204, 77, 0.8],
    orbBg: [24, 62, 108]
  },
  {
    at: 450,
    bg: [255, 251, 243],
    celestialCore: [255, 196, 54],
    celestialGlow: [255, 174, 44, 0.82],
    orbBg: [27, 73, 128]
  },
  {
    at: 660,
    bg: [252, 240, 222],
    celestialCore: [255, 162, 66],
    celestialGlow: [255, 132, 60, 0.84],
    orbBg: [52, 42, 76]
  },
  {
    at: 735,
    bg: [244, 214, 182],
    celestialCore: [255, 142, 70],
    celestialGlow: [248, 110, 82, 0.84],
    orbBg: [62, 34, 68]
  },
  {
    at: 770,
    bg: [212, 162, 134],
    celestialCore: [255, 122, 84],
    celestialGlow: [242, 92, 118, 0.84],
    orbBg: [60, 28, 66]
  },
  {
    at: 795,
    bg: [134, 96, 106],
    celestialCore: [255, 118, 96],
    celestialGlow: [232, 96, 142, 0.82],
    orbBg: [50, 24, 60]
  },
  {
    at: 825,
    bg: [66, 52, 82],
    celestialCore: [252, 188, 136],
    celestialGlow: [194, 148, 232, 0.8],
    orbBg: [34, 26, 58]
  },
  {
    at: 870,
    bg: [34, 40, 62],
    celestialCore: [246, 228, 172],
    celestialGlow: [168, 192, 255, 0.76],
    orbBg: [20, 29, 54]
  },
  {
    at: 960,
    bg: [12, 15, 22],
    celestialCore: [216, 232, 255],
    celestialGlow: [148, 192, 255, 0.78],
    orbBg: [13, 20, 38]
  },
  {
    at: 1439,
    bg: [9, 12, 18],
    celestialCore: [210, 228, 255],
    celestialGlow: [138, 180, 255, 0.76],
    orbBg: [10, 15, 30]
  }
];

// 6 distinct colorful celestial SVG stages across the 24h cycle:
// dawn (05:00-08:15), morning (08:15-12:00), afternoon (12:00-16:30),
// sunset (16:30-19:20), crescent (19:20-23:15), fullmoon (23:15-05:00)
const CELESTIAL_STAGES = [
  { key: "dawn", start: 0, end: 195 },
  { key: "morning", start: 195, end: 420 },
  { key: "afternoon", start: 420, end: 690 },
  { key: "sunset", start: 690, end: 860 },
  { key: "crescent", start: 860, end: 1095 },
  { key: "fullmoon", start: 1095, end: 1440 }
];
const STAGE_BLEND = 40;

const DARK_INK_COOL = [22, 34, 48];
const DARK_INK_WARM = [30, 22, 18];
const DARK_INK_DEEP = [4, 4, 6];
const LIGHT_INK = [243, 245, 250];
const WHITE = [255, 255, 255];
const BUTTON_DARK_INK = [18, 21, 30];

function clamp(value, min, max) {
  return Math.min(max, Math.max(min, value));
}

function lerp(a, b, t) {
  return a + (b - a) * t;
}

function smoothstep(edge0, edge1, x) {
  const t = clamp((x - edge0) / (edge1 - edge0), 0, 1);
  return t * t * (3 - 2 * t);
}

function mixRgb(from, to, t) {
  return [
    Math.round(lerp(from[0], to[0], t)),
    Math.round(lerp(from[1], to[1], t)),
    Math.round(lerp(from[2], to[2], t))
  ];
}

function toRgb([r, g, b]) {
  return `rgb(${r}, ${g}, ${b})`;
}

function lerpRgba(from, to, t) {
  const r = Math.round(lerp(from[0], to[0], t));
  const g = Math.round(lerp(from[1], to[1], t));
  const b = Math.round(lerp(from[2], to[2], t));
  const a = Number(lerp(from[3], to[3], t).toFixed(3));
  return `rgba(${r}, ${g}, ${b}, ${a})`;
}

function srgbToLinear(channel) {
  const c = channel / 255;
  return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
}

export function relativeLuminance([r, g, b]) {
  return 0.2126 * srgbToLinear(r) + 0.7152 * srgbToLinear(g) + 0.0722 * srgbToLinear(b);
}

export function contrastRatio(rgbA, rgbB) {
  const lumA = relativeLuminance(rgbA);
  const lumB = relativeLuminance(rgbB);
  const lighter = Math.max(lumA, lumB);
  const darker = Math.min(lumA, lumB);
  return (lighter + 0.05) / (darker + 0.05);
}

function readableAccentText(accentRgb, textRgb, bgRgb) {
  // Keep as much of the accent hue as possible where the dusk palette changes.
  for (let step = 0; step < 10; step++) {
    const candidate = mixRgb(accentRgb, textRgb, step / 10);
    if (contrastRatio(candidate, bgRgb) >= 4.4) return candidate;
  }
  return textRgb;
}

function computeReadablePalette(bgRgb, minute) {
  const bgLum = relativeLuminance(bgRgb);
  // Flip cleanly at WCAG luminance midpoint (~0.186) where both deep ink and pure white exceed 4.5:1
  const isLightSurface = bgLum >= 0.186;

  if (isLightSurface) {
    const warmth = smoothstep(240, 660, minute);
    const duskDepth = smoothstep(720, 785, minute);
    const baseDark = mixRgb(DARK_INK_COOL, DARK_INK_WARM, warmth);
    const textRgb = mixRgb(baseDark, DARK_INK_DEEP, duskDepth);

    // Warm burnt-amber in morning/afternoon, deepening into rich mahogany-amber at sunset
    const dayAccent = mixRgb([172, 82, 6], [156, 66, 8], warmth);
    const accentRgb = mixRgb(dayAccent, [72, 24, 14], duskDepth);
    const accentContrastRgb = WHITE;
    const shadow = duskDepth > 0.4
      ? "rgba(46, 20, 18, 0.24)"
      : warmth < 0.5
        ? "rgba(30, 68, 108, 0.15)"
        : "rgba(116, 74, 34, 0.17)";

    return { textRgb, accentRgb, accentContrastRgb, shadow };
  }

  // On dark/dusk surfaces, use pure crisp white near twilight and soft starlight white in deep night
  const deepNight = smoothstep(795, 870, minute);
  const textRgb = mixRgb(WHITE, LIGHT_INK, deepNight);

  // Lift accent to bright warm gold right after the dusk flip, settling to signature amber at night
  const nightMix = smoothstep(825, 960, minute);
  const duskLift = 1 - smoothstep(785, 835, minute);
  const eveningAccent = mixRgb([255, 174, 78], [255, 161, 38], nightMix);
  const accentRgb = mixRgb(eveningAccent, [255, 224, 138], duskLift);
  const accentContrastRgb = BUTTON_DARK_INK;
  const shadow = deepNight < 0.5
    ? "rgba(255, 232, 214, 0.22)"
    : nightMix < 0.5
      ? "rgba(210, 200, 255, 0.18)"
      : "rgba(255, 255, 255, 0.15)";

  return { textRgb, accentRgb, accentContrastRgb, shadow };
}

function computeStageWeights(minute) {
  const weights = {};
  let activeStage = CELESTIAL_STAGES[0].key;
  let maxWeight = -1;

  for (let i = 0; i < CELESTIAL_STAGES.length; i++) {
    const stage = CELESTIAL_STAGES[i];
    const fadeIn = i === 0
      ? 1
      : smoothstep(stage.start - STAGE_BLEND, stage.start + STAGE_BLEND, minute);
    const fadeOut = i === CELESTIAL_STAGES.length - 1
      ? 1
      : 1 - smoothstep(stage.end - STAGE_BLEND, stage.end + STAGE_BLEND, minute);
    const weight = Number((fadeIn * fadeOut).toFixed(3));
    weights[stage.key] = weight;
    if (weight > maxWeight) {
      maxWeight = weight;
      activeStage = stage.key;
    }
  }

  return { weights, activeStage };
}

export function getCycleMinuteFromDate(date = new Date()) {
  const localMinutes = date.getHours() * 60 + date.getMinutes() + date.getSeconds() / 60;
  return (localMinutes - CYCLE_START_MINUTE + CYCLE_MINUTES) % CYCLE_MINUTES;
}

export function formatCycleTime(cycleMinute) {
  const normalized = ((Math.round(cycleMinute) + CYCLE_START_MINUTE) % CYCLE_MINUTES + CYCLE_MINUTES) % CYCLE_MINUTES;
  const hours24 = Math.floor(normalized / 60);
  const minutes = normalized % 60;
  const period = hours24 >= 12 ? "PM" : "AM";
  const hours12 = hours24 % 12 || 12;
  return `${hours12}:${String(minutes).padStart(2, "0")} ${period}`;
}

export function getPhaseLabel(cycleMinute) {
  // 05:00-11:59 Morning, 12:00-16:59 Afternoon, 17:00-19:59 Evening, 20:00-04:59 Night
  if (cycleMinute < 420) return "Morning";
  if (cycleMinute < 720) return "Afternoon";
  if (cycleMinute < 900) return "Evening";
  return "Night";
}

export function computeTheme(rawCycleMinute) {
  const minute = clamp(rawCycleMinute, 0, CYCLE_MINUTES - 1);
  let start = THEME_STOPS[0];
  let end = THEME_STOPS[THEME_STOPS.length - 1];

  for (let i = 0; i < THEME_STOPS.length - 1; i++) {
    if (minute >= THEME_STOPS[i].at && minute <= THEME_STOPS[i + 1].at) {
      start = THEME_STOPS[i];
      end = THEME_STOPS[i + 1];
      break;
    }
  }

  const span = Math.max(1, end.at - start.at);
  const localT = clamp((minute - start.at) / span, 0, 1);
  const eased = localT * localT * (3 - 2 * localT);
  const bgRgb = mixRgb(start.bg, end.bg, eased);
  const { textRgb, accentRgb, accentContrastRgb, shadow } = computeReadablePalette(bgRgb, minute);
  const { weights, activeStage } = computeStageWeights(minute);
  const isNight = minute >= 860;

  return {
    minute,
    progress: minute / (CYCLE_MINUTES - 1),
    label: getPhaseLabel(minute),
    timeText: formatCycleTime(minute),
    isNight,
    activeStage,
    stageWeights: weights,
    vars: {
      "--background-color": toRgb(bgRgb),
      "--text-color": toRgb(textRgb),
      "--accent-color": toRgb(accentRgb),
      "--accent-text": toRgb(readableAccentText(accentRgb, textRgb, bgRgb)),
      "--accent-contrast": toRgb(accentContrastRgb),
      "--shadow-color": shadow,
      "--celestial-core": toRgb(mixRgb(start.celestialCore, end.celestialCore, eased)),
      "--celestial-glow": lerpRgba(start.celestialGlow, end.celestialGlow, eased),
      "--celestial-orb-bg": toRgb(mixRgb(start.orbBg, end.orbBg, eased))
    }
  };
}

export function applyTheme(theme) {
  if (typeof document === "undefined") return;
  const root = document.documentElement;
  for (const [name, value] of Object.entries(theme.vars)) {
    root.style.setProperty(name, value);
  }
  root.dataset.theme = theme.label.toLowerCase();
  root.dataset.celestial = theme.activeStage;
  const metaThemeColor = document.querySelector('meta[name="theme-color"]');
  if (metaThemeColor) {
    metaThemeColor.setAttribute("content", theme.vars["--background-color"]);
  }
}
