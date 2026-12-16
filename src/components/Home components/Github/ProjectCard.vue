<template>
  <div class="github__card">
    <h3>{{ prettifyRepoName(cardData.name) }}</h3>
    <p>{{cardData.description}}</p>
    <div class="github__card-technology-label">
      <span>{{cardData.language}}</span>
    </div>
    <div v-if="cardData.fork_url" class="github__card-fork">
      Forked from
      <a :href="cardData.fork_url" target="_blank" rel="noopener noreferrer">
        {{ getForkRepositoryName(cardData.fork_url) }}
      </a>
    </div>
    <span>{{ getLastUpdateTime(cardData.pushed_at) }}</span>
    <div class="github__card-actions">
      <a v-if="cardData.homepage" :href="cardData.homepage" target="_blank" rel="noopener noreferrer">
        <button>View <i class="fa fa-external-link" aria-hidden="true"></i></button>
      </a>
      <a :href="cardData.html_url" target="_blank" rel="noopener noreferrer">
        <button>Code <i class="fa fa-external-link" aria-hidden="true"></i></button>
      </a>
    </div>
  </div>
</template>

<script>
const fullDateFormat = new Intl.DateTimeFormat("en-US", {
  month: "short",
  day: "2-digit",
  year: "numeric",
  timeZone: "UTC"
});
const shortDateFormat = new Intl.DateTimeFormat("en-US", {
  month: "short",
  day: "2-digit",
  timeZone: "UTC"
});

export default {
  props: ["cardData"],
  methods: {
    prettifyRepoName(repoName) {
      return repoName.split("-").map(token => token.replace(/\b[a-z]/g, (x) => x.toUpperCase())).join(" ")
    },
    getForkRepositoryName(url) {
      return url.replace(/^https?:\/\/github\.com\//, "").replace(/\/$/, "");
    },
    getLastUpdateTime(time) {
      if (!time) return "";
      const timeDate = new Date(time);
      const timeMs = timeDate.getTime();
      if (Number.isNaN(timeMs)) return "";

      const nowMs = this.$store.state.renderedAt;
      const nowDate = new Date(nowMs);
      const diffMs = Math.max(0, nowMs - timeMs);

      const minutes = Math.floor(diffMs / 60000);
      const hours = diffMs / 3600000;
      const days = Math.floor(diffMs / 86400000);
      const months = Math.floor(days / 30);
      const years = Math.floor(days / 365);
      const startOfDayUtc = Date.UTC(
        timeDate.getUTCFullYear(),
        timeDate.getUTCMonth(),
        timeDate.getUTCDate()
      );
      const daysFromMidnight = Math.floor(Math.max(0, nowMs - startOfDayUtc) / 86400000);

      if (years >= 1 || timeDate.getUTCFullYear() !== nowDate.getUTCFullYear()) {
        return `Updated on ${fullDateFormat.format(timeDate)}`;
      } else if (months >= 1) {
        if (months < 3) {
          return `Updated on ${shortDateFormat.format(timeDate)}`;
        } else {
          return `Updated ${months} months ago`;
        }
      } else if (days >= 1) {
        if (days > 1) return `Updated ${daysFromMidnight} days ago`;
        return "Updated yesterday";
      } else if (Math.floor(hours) >= 1) {
        return `Updated ${Math.ceil(hours)} hours ago`;
      } else if (minutes >= 1) {
        if (minutes > 2) return `Updated ${minutes} minutes ago`;
        return "Updated 1 minute ago";
      } else {
        return "Updated a few moments ago";
      }
    }
  }
};
</script>

<style>
.github__card {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  text-align: center;
  flex-grow: 1;
  flex-basis: 20rem;
  border-radius: 3px;
  margin: 0.5rem;
  box-shadow: 0px 0px 3px 1px var(--shadow-color);
  content-visibility: auto;
  contain-intrinsic-size: auto 240px;
}

.github__card h3 {
  margin: 0.9rem 0.7rem;
}

.github__card p {
  margin: 0.9rem;
}

.github__card-technology-label {
  display: flex;
  justify-content: center;
  padding: 0 0.7rem;
  margin: 0.7rem 0;
}

.github__card-technology-label span {
  flex-grow: 1;
  text-align: center;
  padding: 0.5rem;
  margin: 0.5rem;
  color: var(--accent-contrast, #fff);
  background: var(--accent-color);
  border-radius: 3px;
  max-width: calc(33.33% - 1rem);
}

.github__card > span {
  margin-bottom: 0.9rem;
}

.github__card-fork {
  margin: 0 0.9rem 0.9rem;
}

.github__card-fork a {
  color: var(--accent-text);
}

.github__card-actions {
  display: flex;
}

.github__card-actions a {
  flex: 1;
}

.github__card-actions a:first-child button {
  border-radius: 0 0 0 3px;
}

.github__card-actions a:last-child button {
  border-radius: 0 0 3px 0;
}

.github__card-actions a:only-child button {
  border-radius: 0 0 3px 3px;
}

.github__card button {
  bottom: 0px;
  font-size: 0.9rem;
  width: 100%;
  padding: 1rem;
  border: 1px transparent solid;
  color: var(--accent-contrast, #fff);
  background: var(--accent-color);
  border-radius: 0;
  transition: all 0.3s;
  cursor: pointer;
}

.github__card button:hover {
  border: 1px solid var(--accent-color);
  background: transparent;
  color: var(--accent-text);
}

@media screen and (min-width: 550px) {
  .github__card {
    max-width: calc(50% - 1rem);
  }
}

@media screen and (min-width: 1000px) {
  .github__card {
    max-width: calc(33.33% - 1rem);
  }
}
</style>
