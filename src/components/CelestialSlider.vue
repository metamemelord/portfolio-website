<template>
  <div
    class="celestial-bar"
    :class="{
      'celestial-bar--ready': mounted,
      'celestial-bar--gliding': gliding,
      'celestial-bar--dragging': dragging,
      'celestial-bar--manual': manual,
      'celestial-bar--show-tip': showTip
    }"
    :style="barStyle"
  >
    <div class="celestial-track" aria-hidden="true"></div>
    <div
      class="celestial-orb"
      :class="{ 'celestial-orb--gliding': gliding }"
      aria-hidden="true"
    >
      <!-- 1. Dawn / Sunrise: rosy-gold rising sun peeking over a pastel horizon cloud -->
      <svg
        class="celestial-icon celestial-icon--dawn"
        viewBox="0 0 24 24"
        :style="stageStyle('dawn')"
      >
        <defs>
          <radialGradient id="c-dawn-sun" cx="50%" cy="40%" r="60%">
            <stop offset="0%" stop-color="#fff4b8" />
            <stop offset="55%" stop-color="#ffbe5c" />
            <stop offset="100%" stop-color="#ff7a6b" />
          </radialGradient>
        </defs>
        <path
          d="M12 3.2v2.1M6.2 6.2l1.5 1.5M17.8 6.2l-1.5 1.5M3.8 11.8h2M18.2 11.8h2"
          stroke="#ffd080"
          stroke-width="1.6"
          stroke-linecap="round"
        />
        <circle cx="12" cy="13" r="5" fill="url(#c-dawn-sun)" />
        <path
          d="M4.5 16.5h15a2.2 2.2 0 0 1 0 3.2H4.5a2.2 2.2 0 0 1 0-3.2Z"
          fill="#ffe4ec"
          opacity="0.92"
        />
        <path
          d="M7.5 16.5a3 3 0 0 1 5.6-1.1 2.4 2.4 0 0 1 3.7 1.1Z"
          fill="#ffd1dc"
        />
      </svg>

      <!-- 2. Fresh Morning: bright cheerful lemon-gold sun with crisp rays -->
      <svg
        class="celestial-icon celestial-icon--morning"
        viewBox="0 0 24 24"
        :style="stageStyle('morning')"
      >
        <defs>
          <radialGradient id="c-morning-sun" cx="42%" cy="38%" r="60%">
            <stop offset="0%" stop-color="#fffbe0" />
            <stop offset="55%" stop-color="#ffd93d" />
            <stop offset="100%" stop-color="#ffa62b" />
          </radialGradient>
        </defs>
        <g stroke="#ffe066" stroke-width="1.7" stroke-linecap="round">
          <path d="M12 2.2v2.4M12 19.4v2.4M2.2 12h2.4M19.4 12h2.4" />
        </g>
        <g stroke="#7dd3fc" stroke-width="1.4" stroke-linecap="round">
          <path d="M5.2 5.2l1.6 1.6M17.2 17.2l1.6 1.6M18.8 5.2l-1.6 1.6M6.8 17.2l-1.6 1.6" />
        </g>
        <circle cx="12" cy="12" r="5.1" fill="url(#c-morning-sun)" />
      </svg>

      <!-- 3. Bright Afternoon: blazing warm high-noon sun with solar corona -->
      <svg
        class="celestial-icon celestial-icon--afternoon"
        viewBox="0 0 24 24"
        :style="stageStyle('afternoon')"
      >
        <defs>
          <radialGradient id="c-noon-sun" cx="45%" cy="40%" r="60%">
            <stop offset="0%" stop-color="#fff8b8" />
            <stop offset="50%" stop-color="#ffbf2f" />
            <stop offset="100%" stop-color="#f97316" />
          </radialGradient>
        </defs>
        <path
          d="M12 1.8l1.4 3.4 3.4-1.6-1.1 3.5 3.7.7-2.8 2.4 2.8 2.4-3.7.7 1.1 3.5-3.4-1.6-1.4 3.4-1.4-3.4-3.4 1.6 1.1-3.5-3.7-.7 2.8-2.4-2.8-2.4 3.7-.7-1.1-3.5 3.4 1.6Z"
          fill="#ff9f1c"
          opacity="0.92"
        />
        <circle cx="12" cy="12" r="5.3" fill="url(#c-noon-sun)" />
      </svg>

      <!-- 4. Evening / Sunset: fiery tangerine-to-magenta sun over twilight horizon -->
      <svg
        class="celestial-icon celestial-icon--sunset"
        viewBox="0 0 24 24"
        :style="stageStyle('sunset')"
      >
        <defs>
          <linearGradient id="c-sunset-sun" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#ffe066" />
            <stop offset="50%" stop-color="#ff6b35" />
            <stop offset="100%" stop-color="#e84393" />
          </linearGradient>
        </defs>
        <path
          d="M12 2.8v2.2M5.7 5.8l1.6 1.5M18.3 5.8l-1.6 1.5"
          stroke="#ff9e64"
          stroke-width="1.6"
          stroke-linecap="round"
        />
        <circle cx="12" cy="12.2" r="5.4" fill="url(#c-sunset-sun)" />
        <rect x="3.5" y="15.8" width="17" height="1.9" rx="0.95" fill="#c084fc" />
        <rect x="6.5" y="19" width="11" height="1.5" rx="0.75" fill="#f472b6" opacity="0.85" />
      </svg>

      <!-- 5. Early Night: warm champagne-gold crescent moon with twinkling evening stars -->
      <svg
        class="celestial-icon celestial-icon--crescent"
        viewBox="0 0 24 24"
        :style="stageStyle('crescent')"
      >
        <defs>
          <linearGradient id="c-crescent-moon" x1="15%" y1="10%" x2="85%" y2="90%">
            <stop offset="0%" stop-color="#fff8d6" />
            <stop offset="55%" stop-color="#f6d38b" />
            <stop offset="100%" stop-color="#a5b4fc" />
          </linearGradient>
        </defs>
        <path
          d="M18.8 14.8A7.2 7.2 0 0 1 9.2 5.2a7.2 7.2 0 1 0 9.6 9.6Z"
          fill="url(#c-crescent-moon)"
        />
        <path d="M16.5 4.2l.6 1.6 1.6.6-1.6.6-.6 1.6-.6-1.6-1.6-.6 1.6-.6Z" fill="#fde68a" />
        <circle cx="19.6" cy="10" r="1" fill="#c4b5fd" />
        <circle cx="14.5" cy="9.5" r="0.7" fill="#93c5fd" />
      </svg>

      <!-- 6. Deep Midnight: luminous silver-blue full moon with soft craters & colorful stars -->
      <svg
        class="celestial-icon celestial-icon--fullmoon"
        viewBox="0 0 24 24"
        :style="stageStyle('fullmoon')"
      >
        <defs>
          <radialGradient id="c-full-moon" cx="38%" cy="35%" r="65%">
            <stop offset="0%" stop-color="#ffffff" />
            <stop offset="58%" stop-color="#dbeafe" />
            <stop offset="100%" stop-color="#8bb4f8" />
          </radialGradient>
        </defs>
        <circle cx="11.2" cy="12.5" r="6.2" fill="url(#c-full-moon)" />
        <circle cx="9.2" cy="10.4" r="1.4" fill="#93b4e8" opacity="0.55" />
        <circle cx="13.4" cy="13.8" r="1.1" fill="#93b4e8" opacity="0.5" />
        <circle cx="9.8" cy="15.2" r="0.8" fill="#93b4e8" opacity="0.45" />
        <path d="M19.2 3.8l.55 1.45 1.45.55-1.45.55-.55 1.45-.55-1.45-1.45-.55 1.45-.55Z" fill="#fde68a" />
        <circle cx="4.4" cy="5.6" r="1" fill="#c4b5fd" />
        <circle cx="19.8" cy="18.2" r="0.9" fill="#7dd3fc" />
      </svg>
    </div>
    <div class="celestial-tooltip" aria-hidden="true">
      <span class="celestial-tooltip__phase">{{ theme.label }}</span>
      <span class="celestial-tooltip__dot">·</span>
      <span class="celestial-tooltip__time">{{ theme.timeText }}</span>
    </div>
    <input
      class="celestial-range"
      type="range"
      min="0"
      max="1439"
      step="1"
      :value="Math.round(cycleMinute)"
      aria-label="Slide to change time-of-day theme"
      :aria-valuetext="`${theme.label}, ${theme.timeText}`"
      @pointerdown="startDrag"
      @pointerup="endDrag"
      @pointercancel="endDrag"
      @change="endDrag"
      @input="onSlide"
    >
  </div>
</template>

<script>
import { applyTheme, computeTheme, getCycleMinuteFromDate } from "../theme";

export default {
  name: "CelestialSlider",
  data() {
    return {
      mounted: false,
      gliding: false,
      dragging: false,
      manual: false,
      introTip: false,
      slideTip: false,
      cycleMinute: 0,
      displayProgress: 0
    };
  },
  computed: {
    showTip() {
      return this.introTip || this.dragging || this.slideTip;
    },
    theme() {
      return computeTheme(this.cycleMinute);
    },
    barStyle() {
      return {
        "--orb-progress": String(this.displayProgress),
        "--celestial-core": this.theme.vars["--celestial-core"],
        "--celestial-glow": this.theme.vars["--celestial-glow"],
        "--celestial-orb-bg": this.theme.vars["--celestial-orb-bg"]
      };
    }
  },
  mounted() {
    const nowMinute = getCycleMinuteFromDate(new Date());
    const initialTheme = computeTheme(nowMinute);
    this.cycleMinute = nowMinute;
    applyTheme(initialTheme);

    const reduceMotion = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
    this.introTip = true;
    this.introTipTimer = setTimeout(() => {
      this.introTip = false;
    }, reduceMotion ? 2000 : 2600);

    if (reduceMotion) {
      this.displayProgress = initialTheme.progress;
      this.mounted = true;
    } else {
      this.displayProgress = 0;
      this.mounted = true;
      this.glideStartTimer = setTimeout(() => {
        if (this.manual) return;
        this.gliding = true;
        this.displayProgress = initialTheme.progress;
        this.glideEndTimer = setTimeout(() => {
          this.gliding = false;
        }, 1050);
      }, 150);
    }

    this.clockTimer = setInterval(this.syncWithClock, 15000);
  },
  beforeUnmount() {
    this.stopClock();
    this.clearTipTimers();
    this.endDrag();
  },
  methods: {
    clearTipTimers() {
      if (this.introTipTimer) {
        clearTimeout(this.introTipTimer);
        this.introTipTimer = null;
      }
      if (this.slideTipTimer) {
        clearTimeout(this.slideTipTimer);
        this.slideTipTimer = null;
      }
    },
    stageStyle(key) {
      const weight = this.theme.stageWeights[key] ?? 0;
      const scale = 0.72 + weight * 0.28;
      return {
        opacity: weight,
        transform: `scale(${scale.toFixed(3)})`
      };
    },
    stopClock() {
      if (this.clockTimer) {
        clearInterval(this.clockTimer);
        this.clockTimer = null;
      }
      if (this.glideStartTimer) {
        clearTimeout(this.glideStartTimer);
        this.glideStartTimer = null;
      }
      if (this.glideEndTimer) {
        clearTimeout(this.glideEndTimer);
        this.glideEndTimer = null;
      }
      this.gliding = false;
    },
    syncWithClock() {
      if (this.manual) return;
      const nowMinute = getCycleMinuteFromDate(new Date());
      const nextTheme = computeTheme(nowMinute);
      this.cycleMinute = nowMinute;
      this.displayProgress = nextTheme.progress;
      applyTheme(nextTheme);
    },
    startDrag() {
      this.dragging = true;
      this.introTip = false;
      this.clearTipTimers();
      document.documentElement.classList.add("theme-dragging");
    },
    endDrag() {
      this.dragging = false;
      this.slideTip = false;
      if (typeof document !== "undefined") {
        document.documentElement.classList.remove("theme-dragging");
      }
    },
    onSlide(event) {
      const value = Number(event.target.value);
      if (Number.isNaN(value)) return;
      if (!this.manual) {
        this.manual = true;
        this.stopClock();
      }
      this.introTip = false;
      if (!this.dragging) {
        this.slideTip = true;
        if (this.slideTipTimer) clearTimeout(this.slideTipTimer);
        this.slideTipTimer = setTimeout(() => {
          this.slideTip = false;
        }, 1200);
      }
      const nextTheme = computeTheme(value);
      this.cycleMinute = nextTheme.minute;
      this.displayProgress = nextTheme.progress;
      applyTheme(nextTheme);
    }
  }
};
</script>

<style>
.celestial-bar {
  position: absolute;
  left: 0;
  right: 0;
  bottom: -1px;
  height: 3px;
  z-index: 3;
  --orb-progress: 0;
  --orb-x: calc(16px + (100% - 32px) * var(--orb-progress));
}

.celestial-track {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    90deg,
    #fda4af 0%,
    #7dd3fc 14%,
    #fde047 28%,
    #fbbf24 42%,
    #fb7185 55%,
    #818cf8 66%,
    #3b4b8a 82%,
    #1b2340 100%
  );
  opacity: 0.82;
  transition: opacity 180ms ease;
}

.celestial-bar:hover .celestial-track,
.celestial-bar--dragging .celestial-track,
.celestial-bar:focus-within .celestial-track {
  opacity: 1;
}

.celestial-orb {
  position: absolute;
  top: 50%;
  left: var(--orb-x);
  width: 26px;
  height: 26px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: var(--celestial-orb-bg, #141923);
  border: 1.5px solid var(--celestial-core, #ffd666);
  box-shadow: 0 0 11px 2px var(--celestial-glow, rgba(255, 192, 68, 0.7));
  transform: translate(-50%, -50%) scale(0.95);
  opacity: 0;
  pointer-events: none;
  transition: transform 180ms ease, opacity 240ms ease, box-shadow 220ms ease, border-color 220ms ease, background-color 220ms ease;
}

.celestial-bar--ready .celestial-orb {
  opacity: 1;
}

.celestial-orb--gliding {
  transition: left 950ms cubic-bezier(0.22, 1, 0.36, 1), transform 180ms ease, opacity 240ms ease;
}

.celestial-bar:hover .celestial-orb,
.celestial-bar--dragging .celestial-orb,
.celestial-bar:focus-within .celestial-orb {
  transform: translate(-50%, -50%) scale(1.2);
}

.celestial-bar:focus-within .celestial-orb {
  outline: 2px solid #ffd097;
  outline-offset: 2px;
}

.portfolio-header .celestial-orb svg.celestial-icon {
  position: absolute;
  width: 19px;
  height: 19px;
  fill: none;
  stroke: none;
  transition: opacity 140ms linear, transform 140ms linear;
}

.celestial-tooltip {
  position: absolute;
  top: 18px;
  left: clamp(5.25rem, var(--orb-x), calc(100% - 5.25rem));
  transform: translateX(-50%) translateY(-4px);
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.22rem 0.55rem;
  border-radius: 999px;
  background: rgb(19 23 30 / 95%);
  border: 1px solid rgb(255 255 255 / 16%);
  color: #f6f7f9;
  font-size: 0.72rem;
  font-weight: 600;
  white-space: nowrap;
  letter-spacing: 0.01em;
  box-shadow: 0 6px 16px rgb(0 0 0 / 28%);
  opacity: 0;
  pointer-events: none;
  transition: opacity 160ms ease, transform 160ms ease;
}

.celestial-tooltip__phase {
  color: var(--celestial-core, #ffd666);
}

.celestial-tooltip__dot {
  opacity: 0.55;
}

.celestial-bar--gliding .celestial-tooltip {
  transition: left 950ms cubic-bezier(0.22, 1, 0.36, 1), opacity 240ms ease, transform 240ms ease;
}

.celestial-bar--show-tip .celestial-tooltip {
  opacity: 1;
  transform: translateX(-50%) translateY(0);
}

.celestial-range {
  position: absolute;
  left: 0;
  right: 0;
  top: calc(50% + 3px);
  width: 100%;
  height: 26px;
  margin: 0;
  padding: 0;
  transform: translateY(-50%);
  opacity: 0;
  cursor: grab;
  touch-action: none;
  -webkit-appearance: none;
  appearance: none;
}

.celestial-range::-webkit-slider-thumb {
  -webkit-appearance: none;
  appearance: none;
  width: 32px;
  height: 32px;
}

.celestial-range::-moz-range-thumb {
  width: 32px;
  height: 32px;
  border: 0;
}

.celestial-bar--dragging .celestial-range {
  cursor: grabbing;
}

@media (prefers-reduced-motion: reduce) {
  .celestial-orb,
  .celestial-orb--gliding,
  .celestial-tooltip,
  .portfolio-header .celestial-orb svg.celestial-icon {
    transition: none;
  }
}
</style>
