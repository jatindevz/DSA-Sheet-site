<script lang="ts">
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Layers from "@lucide/svelte/icons/layers";
  import { exerciseURL } from "#lib/areas/sheets/navigation.ts";
  import type { components } from "#lib/server/schema.d.ts";
  type Item = components["schemas"]["Item"];
  let { current, items, back }: { current: Item; items: Item[]; back: string } =
    $props();
</script>

{#if items.length}
  <section class="panel" aria-labelledby="suggestions">
    <h2 id="suggestions">
      <Layers size={18} color="var(--blue)" />Recommended next
    </h2>
    {#each items as item (item.id)}
      {@const shared = item.topics.filter((topic) =>
        current.topics.includes(topic),
      )}
      <a href={exerciseURL(item.id, back)}>
        <span class="title">{item.title}</span>
        <span class="meta">
          {#if item.kind === "coding"}
            <span class={"badge " + item.difficulty}
              >{item.difficulty || "Coding"}</span
            >
            {shared.at(-1) || item.topics[0] || "DSA"}
          {:else}
            <span class="badge violet">Chapter {item.chapter}</span>System
            design
          {/if}
        </span>
        <ChevronRight size={17} />
      </a>
    {/each}
  </section>
{/if}

<style>
  section {
    padding: 19px 23px 7px;
    min-width: 0;
  }
  h2,
  .meta {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  h2 {
    font-size: 1.06rem;
    margin-bottom: 5px;
  }
  a {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 5px 10px;
    padding: 12px 0;
    text-decoration: none;
    color: var(--muted);
    overflow-wrap: anywhere;
  }
  a + a {
    border-top: 1px solid var(--line);
  }
  a :global(svg) {
    grid-column: 2;
    grid-row: 1 / 3;
  }
  .title {
    color: var(--ink);
    line-height: 1.32;
    font-size: 0.96rem;
    font-weight: 625;
    letter-spacing: -0.015em;
  }
  a:hover,
  a:hover .title {
    color: var(--blue);
  }
  .meta {
    font-size: 0.81rem;
  }
  .badge {
    font-size: 0.75rem;
    padding: 2px 7px;
  }
</style>
