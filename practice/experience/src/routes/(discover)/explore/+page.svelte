<script lang="ts">
  import { brandName } from "#lib/design/brand.ts";
  import { page } from "$app/state";
  import Search from "@lucide/svelte/icons/search";
  import ExerciseRow from "#lib/design/ExerciseRow.svelte";
  import Pagination from "#lib/design/Pagination.svelte";
  import type { PageProps } from "./$types";
  let { data }: PageProps = $props();
  let q = $derived(data.query);
  let tabs = [
    ["", "All exercises"],
    ["coding", "Coding"],
    ["design", "System design"],
  ];
  const returnTo = $derived(encodeURIComponent("/explore" + page.url.search));
</script>

<svelte:head><title>Explore · {brandName}</title></svelte:head>
<div class="page-head">
  <h1>Explore</h1>
  <p>Find a coding problem or work through a system design chapter.</p>
</div>
<nav aria-label="Exercise type" class="row">
  {#each tabs as tab}<a
      class="text-link"
      class:active={q.kind === tab[0]}
      href={"/explore" + (tab[0] ? "?kind=" + tab[0] : "")}
      aria-current={q.kind === tab[0] ? "page" : undefined}>{tab[1]}</a
    >{/each}
</nav>
{#key page.url.search}
  <form action="/explore" method="GET">
    {#if q.kind}<input type="hidden" name="kind" value={q.kind} />{/if}
    <label class="search"
      ><Search size={18} /><input
        type="search"
        name="q"
        aria-label="Search titles"
        maxlength="200"
        value={q.q}
        placeholder="Search titles"
      /></label
    >
    {#if q.kind !== "design"}
      <select aria-label="Coding topic" name="topic" value={q.topic}
        ><option value="">All topics</option>{#each data.topics as topic}<option
            >{topic}</option
          >{/each}</select
      >
      <select aria-label="Difficulty" name="difficulty" value={q.difficulty}
        ><option value="">Any level</option><option>Easy</option><option
          >Medium</option
        ><option>Hard</option></select
      >
      {#if data.companies.length}<select
          aria-label="Company CSV"
          name="company"
          value={q.company}
          ><option value="">All companies</option
          >{#each data.companies as company}<option value={company}
              >{company.replaceAll("-", " ")}</option
            >{/each}</select
        >{/if}
    {/if}
    <button class="button">Search</button>
  </form>
{/key}
{#if q.company}<p class="muted small">
    Matches in the local {q.company} CSV across all recorded periods. The source doesn’t
    specify a collection date.
  </p>{/if}
<div class="between results">
  <h2>
    {data.total.toLocaleString("en-US")}
    {data.total === 1 ? "exercise" : "exercises"}
  </h2>
  {#if page.url.search}<a href="/explore" class="text-link small"
      >Clear filters</a
    >{/if}
</div>
{#each data.items as item (item.id)}
  <ExerciseRow {item} href={"/practice/" + item.id + "?from=" + returnTo} />
{:else}
  <div class="empty">
    <h2>No exercises found</h2>
    <p class="muted">Try a shorter title or remove a filter.</p>
    <a class="button secondary" href="/explore">Show all exercises</a>
  </div>
{/each}
<Pagination current={q.page} total={data.total} />

<style>
  nav {
    gap: 24px;
    border-bottom: 1px solid var(--line);
  }
  nav a {
    color: var(--muted);
    padding: 0 0 9px;
    border-bottom: 3px solid transparent;
    margin-bottom: -1px;
  }
  nav a.active {
    color: var(--blue);
    border-color: var(--blue);
  }
  form {
    display: flex;
    gap: 12px;
    margin: 24px 0;
    align-items: center;
  }
  .search {
    position: relative;
    flex: 2 1 250px;
  }
  .search :global(svg) {
    position: absolute;
    top: 14px;
    left: 14px;
    color: var(--muted);
  }
  input {
    padding-left: 42px;
  }
  select {
    flex: 1;
    width: auto;
    min-width: 128px;
    text-transform: capitalize;
  }
  .results {
    min-height: 56px;
    border-bottom: 1px solid var(--line);
  }
  @media (max-width: 900px) {
    form {
      display: grid;
      grid-template-columns: 1fr 1fr;
    }
    .search {
      grid-column: 1/-1;
    }
    select {
      width: 100%;
      min-width: 0;
    }
  }
  @media (max-width: 520px) {
    nav {
      gap: 14px;
      font-size: 0.89rem;
    }
    .search {
      grid-column: 1/-1;
    }
    form {
      gap: 9px;
    }
    select {
      font-size: 0.9rem;
      padding: 9px 6px;
    }
  }
  @media (max-width: 360px) {
    nav {
      gap: 10px;
      font-size: 0.82rem;
    }
  }
</style>
