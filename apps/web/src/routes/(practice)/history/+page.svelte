<script lang="ts">
  import RowIcon from "#lib/design/RowIcon.svelte";
  import { brandName } from "#lib/design/brand.ts";
  import { page } from "$app/state";
  import { calendar } from "#lib/areas/dates.ts";
  import Pagination from "#lib/design/Pagination.svelte";
  import type { PageProps } from "./$types";
  let { data }: PageProps = $props();
  const labels: Record<string, string> = {
    tried: "Tried",
    solved: "Solved",
    again: "Again",
    help: "With help",
    unaided: "Unaided",
    restart: "Restarted",
  };
  const returnTo = $derived(encodeURIComponent("/history" + page.url.search));
</script>

<svelte:head><title>History · {brandName}</title></svelte:head>
<div class="page-head">
  <h1>Practice history</h1>
  <p>Review your results and the dates scheduled after each session.</p>
</div>
<div class="summary panel">
  <div><strong>{data.solved}</strong>Exercises completed</div>
  <div><strong>{data.reviews}</strong>Reviews recorded</div>
  <div><strong>{data.unaided} / {data.reviews}</strong>Unaided recalls</div>
</div>
<h2>Activity</h2>
{#each data.events as entry}
  <a class="entry" href={"/practice/" + entry.id + "?from=" + returnTo}>
    <span class="muted small"
      >{calendar(entry.day, {
        day: "numeric",
        month: "short",
        year: "numeric",
      })}</span
    >
    <h3>{entry.title}</h3>
    <span
      class="badge"
      class:green={entry.outcome === "unaided" || entry.outcome === "solved"}
      >{entry.kind === "design" && entry.outcome === "solved"
        ? "Studied"
        : labels[entry.outcome]}</span
    >
    <span class="muted small"
      >{entry.due ? "Next " + calendar(entry.due) : "In maintenance"}</span
    ><RowIcon name="next" size={17} />
  </a>
{:else}
  <section class="empty">
    <h3>No practice recorded yet</h3>
    <p class="muted">Save your first result to see it here.</p>
    <a class="button" href="/today">Go to Today</a>
  </section>
{/each}
<Pagination current={data.page} total={data.total} />

<style>
  .summary,
  .entry {
    display: grid;
    align-items: center;
    gap: 16px;
  }
  .summary {
    grid-template-columns: repeat(3, 1fr);
    margin-bottom: 32px;
    font-size: 0.91rem;
    color: var(--muted);
  }
  strong {
    display: block;
    font: 600 2rem/1.3 var(--serif);
    color: var(--ink);
  }
  h2 {
    border-bottom: 1px solid var(--line);
    padding-bottom: 14px;
  }
  .entry {
    content-visibility: auto;
    contain-intrinsic-block-size: auto 30px;
    grid-template-columns: 105px 1fr 105px 120px auto;
    border-bottom: 1px solid var(--line);
    padding: 22px 0;
    color: var(--ink);
    text-decoration: none;
  }
  .entry:hover h3 {
    color: var(--blue);
  }
  .badge {
    justify-self: start;
  }
  @media (max-width: 680px) {
    .entry {
      contain-intrinsic-block-size: auto 66px;
      grid-template-columns: 1fr auto;
      gap: 8px;
    }
    .entry h3 {
      grid-row: 1;
      grid-column: 1/-1;
    }
    .entry :global(svg) {
      display: none;
    }
    .summary {
      gap: 8px;
      font-size: 0.81rem;
      align-items: start;
    }
    strong {
      font-size: 1.5rem;
    }
  }
</style>
