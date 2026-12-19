<script lang="ts">
  import CodeXml from "@lucide/svelte/icons/code-xml";
  import Network from "@lucide/svelte/icons/network";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Repeat2 from "@lucide/svelte/icons/repeat-2";
  import type { components } from "#lib/server/schema.d.ts";
  import { calendar } from "#lib/areas/dates.ts";
  let {
    item,
    index,
    today = "",
    href,
  }: {
    item: components["schemas"]["Item"];
    index?: number;
    today?: string;
    href: string;
  } = $props();
</script>

<a class="item" {href}>
  {#if index !== undefined}<span class="number"
      >{String(index + 1).padStart(2, "0")}</span
    >{/if}
  {#if item.kind === "coding"}<span class="tile blue"
      ><CodeXml size={23} /></span
    >{:else}<span class="tile violet"><Network size={22} /></span>{/if}
  <div class="title">
    <h3>{item.title}</h3>
    <div class="tags">
      {#if item.kind === "coding"}
        <span class={"badge " + item.difficulty}>{item.difficulty}</span>
        {#each item.topics.slice(0, 2) as t}<span>{t}</span>{/each}
      {:else}<span class="badge violet">System design</span><span
          >Chapter {item.chapter}</span
        >{/if}
    </div>
  </div>
  {#if today}<span class="status" class:review={item.due !== ""}
      >{#if item.due}<Repeat2 size={15} />{item.due < today
          ? "Due " + calendar(item.due)
          : item.solved
            ? "Review"
            : "Retry"}{:else}New{/if}</span
    >{/if}
  <ChevronRight size={19} color="var(--muted)" strokeWidth={1.65} />
</a>

<style>
  .item {
    display: flex;
    align-items: center;
    gap: 18px;
    text-decoration: none;
    color: var(--ink);
    min-height: 105px;
    padding: 18px 4px;
    border-bottom: 1px solid var(--line);
  }
  .item:hover h3 {
    color: var(--blue);
    text-decoration: underline;
    text-underline-offset: 0.2em;
  }
  .number {
    color: var(--muted);
    font-size: 0.88rem;
    letter-spacing: 0.02em;
  }
  .tile {
    display: grid;
    place-items: center;
    width: 46px;
    flex: none;
    height: 46px;
    border-radius: 11px;
  }
  .title {
    min-width: 0;
    flex: 1;
    overflow-wrap: anywhere;
  }
  .tags,
  .status {
    display: flex;
    align-items: center;
    color: var(--muted);
    font-size: 0.85rem;
    gap: 10px;
    flex-wrap: wrap;
  }
  .tags {
    margin-top: 7px;
    row-gap: 4px;
  }
  .tags > span:nth-child(n + 3):before {
    content: "·";
    margin-right: 10px;
  }
  .status {
    gap: 5px;
    font-size: 0.86rem;
  }
  .review {
    color: var(--blue);
    font-weight: 600;
  }
  @media (max-width: 700px) {
    .item {
      gap: 12px;
      padding: 18px 0;
    }
    .number {
      display: none;
    }
    .tile {
      width: 38px;
      height: 38px;
    }
    .tags > span:nth-child(n + 3) {
      display: none;
    }
    h3 {
      font-size: 1rem;
    }
    .tags {
      font-size: 0.8rem;
      gap: 7px;
    }
    .status:not(.review) {
      display: none;
    }
  }
  @media (max-width: 440px) {
    .item {
      display: grid;
      grid-template-columns: auto 1fr auto;
      gap: 4px 11px;
    }
    .item :global(svg:last-child:not(span svg)) {
      grid-row: 1;
      grid-column: 3;
    }
    .review {
      grid-column: 2;
    }
    .tags {
      margin-top: 5px;
    }
    .tile {
      align-self: start;
      margin-top: 2px;
    }
  }
</style>
