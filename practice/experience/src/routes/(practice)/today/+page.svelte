<script lang="ts">
  import { navigating } from "$app/state";
  import { brandName } from "#lib/design/brand.ts";
  import {
    exerciseURL,
    sheetNames,
    sheetURL,
  } from "#lib/areas/sheets/navigation.ts";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import CalendarDays from "@lucide/svelte/icons/calendar-days";
  import Check from "@lucide/svelte/icons/check";
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
  import CircleCheck from "@lucide/svelte/icons/circle-check";
  import SlidersHorizontal from "@lucide/svelte/icons/sliders-horizontal";
  import ReviewGuide from "#lib/areas/agenda/ReviewGuide.svelte";
  import Pagination from "#lib/design/Pagination.svelte";
  import Repeat2 from "@lucide/svelte/icons/repeat-2";
  import Layers from "@lucide/svelte/icons/layers";
  import Target from "@lucide/svelte/icons/target";
  import Gauge from "@lucide/svelte/icons/gauge";
  import { calendar, shift, tracks } from "#lib/areas/dates.ts";
  import ExerciseRow from "#lib/design/ExerciseRow.svelte";
  import Landscape from "#lib/areas/agenda/Landscape.svelte";
  import type { PageProps } from "./$types";
  let { data }: PageProps = $props();
  let plan = $derived(data.plan);
  let firstDue = $derived(
    data.planned[0] ??
      (data.due ? (data.reviewQueue?.first ?? data.extra[0]) : null),
  );
  let fresh = $derived(data.fresh);
  // Direct loads include the full native disclosure for no-JS users.
  // A client-side visit can wait to mount hidden rows until the first open.
  let backlogMounted = $state(navigating.from === null);
  let extraCount = $derived(data.due - data.planned.length);
  let extraLabel = $derived(
    extraCount + (extraCount === 1 ? " review" : " reviews"),
  );
  let extraOffset = $derived(
    data.page === 1 ? data.planned.length : 25 * (data.page - 1),
  );
  const mondayOffset = $derived(
    (new Date(data.today + "T00:00:00Z").getUTCDay() + 6) % 7,
  );
  const week = $derived(
    Array.from({ length: 7 }, (_, i) => shift(data.today, i - mondayOffset)),
  );
</script>

<svelte:head><title>Today’s practice · {brandName}</title></svelte:head>
<section class="hero">
  <div>
    <div class="eyebrow">
      <CalendarDays size={17} color="var(--blue)" />{calendar(data.today, {
        weekday: "long",
        month: "long",
        day: "numeric",
      })}
    </div>
    <h1>Today’s practice</h1>
    {#if firstDue}
      <p>
        {#if !data.planned.length}
          Daily goal reached
        {:else}
          {data.planned.length}
          {data.planned.length === 1 ? "review" : "reviews"}
          {#if fresh.length}
            due <span>·</span> {fresh.length} new in your plan
          {:else}
            {data.done ? "left in your plan" : "in your plan"}
          {/if}
        {/if}
      </p>
      <a
        class="button"
        data-sveltekit-preload-code="viewport"
        href={exerciseURL(firstDue.id, "/today")}
      >
        {data.planned.length ? "Start review" : "Review one more"}
        <ArrowRight size={19} />
      </a>
    {:else if fresh.length}
      <p>
        {fresh.length} new {fresh.length === 1 ? "exercise" : "exercises"}
        {data.done ? "left" : "in your plan"}
      </p>
      <a
        class="button"
        data-sveltekit-preload-code="viewport"
        href={"/practice/" + fresh[0].id}
        >{data.done ? "Continue session" : "Start session"}
        <ArrowRight size={19} /></a
      >
    {:else}
      <p>
        {data.done >= plan.daily
          ? "You reached today’s goal."
          : "You’re caught up for today."}
      </p>
      <a class="button" href="/explore">Explore more <ArrowRight size={18} /></a
      >
    {/if}
  </div>
  <div class="art"><Landscape /></div>
</section>
<div class="columns">
  <div class="session">
    {#if firstDue}
      <section aria-labelledby="due">
        <div class="between heading">
          <h2 id="due">
            <Repeat2 size={20} color="var(--blue)" />
            {#if data.planned.length}
              Due reviews <span class="count">{data.planned.length}</span>
            {:else}
              Optional reviews
            {/if}
          </h2>
          {#if data.due > 1}<span class="muted small">Oldest first</span>{/if}
        </div>
        {#each data.planned as item, i (item.id)}
          <ExerciseRow
            {item}
            index={i}
            today={data.today}
            href={exerciseURL(item.id, "/today")}
          />
        {/each}
        {#if extraCount > 0}
          {#key data.page}
            <details
              class="backlog"
              open={data.expanded}
              ontoggle={(event) => {
                if (event.currentTarget.open) backlogMounted = true;
              }}
            >
              <summary>
                <span class="show">View remaining {extraLabel}</span>
                <span class="hide">Hide remaining {extraLabel}</span>
                <ChevronDown size={18} />
              </summary>
              {#if data.expanded || backlogMounted}
                {#each data.extra as item, i (item.id)}
                  <ExerciseRow
                    {item}
                    index={extraOffset + i}
                    today={data.today}
                    href={exerciseURL(item.id, "/today?page=" + data.page)}
                  />
                {/each}
                <Pagination current={data.page} total={data.due} />
              {/if}
            </details>
          {/key}
        {/if}
      </section>
    {:else if data.next && fresh.length}
      <div class="caught">
        <CircleCheck size={18} />Reviews up to date
      </div>
    {/if}

    {#if fresh.length && data.page === 1}
      <section aria-labelledby="new-practice">
        <div class="heading">
          <h2 id="new-practice">
            New practice <span class="count">{fresh.length}</span>
          </h2>
        </div>
        {#each fresh as item, i (item.id)}
          <ExerciseRow
            {item}
            index={data.due + i}
            today={data.today}
            href={"/practice/" + item.id}
          />
        {/each}
        {#if !data.due && !data.next}<p class="explainer">
            <Repeat2 size={18} />Your first solve schedules a review in three
            days.
          </p>{/if}
      </section>
    {:else if !data.due && data.page === 1}
      <section class="empty panel">
        <CircleCheck size={32} color="var(--green)" />
        <h2>{data.done ? "Nice work today." : "No new items in this plan"}</h2>
        <p class="muted">
          {data.done >= plan.daily
            ? "Your reviews will appear here when they’re due."
            : "Choose another topic to find more exercises."}
        </p>
        <a class="text-link" href="/history"
          >View history <ArrowRight size={16} /></a
        >
      </section>
    {/if}
  </div>
  <div class="sidebar">
    <aside class="panel">
      <div class="between">
        <h2>Daily plan</h2>
        <a
          href="/account"
          data-sveltekit-preload-code="viewport"
          class="text-link small"><SlidersHorizontal size={16} /> Edit plan</a
        >
      </div>
      <div class="between progress">
        <span>Today’s progress</span><strong>{data.done} / {plan.daily}</strong>
      </div>
      <div class="meter" aria-hidden="true">
        <div
          style:width={Math.min(100, (data.done / plan.daily) * 100) + "%"}
        ></div>
      </div>
      <div class="week">
        {#each week as day}
          {@const active = data.active.includes(day)}
          {@const label = calendar(day)}
          <div
            class:now={day === data.today}
            class:active
            title={label + (active ? " · Practiced" : "")}
          >
            <span>{calendar(day, { weekday: "narrow" })}</span><b
              aria-label={label + (active ? " practiced" : "")}
              >{#if active}<Check size={15} />{:else}{+day.slice(-2)}{/if}</b
            >
          </div>
        {/each}
      </div>
      <dl class="rule">
        {#if plan.track !== "design"}
          <div>
            <dt><Layers size={17} />Source</dt>
            <dd>
              <a
                href={plan.sheet ? sheetURL(plan.sheet, plan.topic) : "/sheets"}
                >{plan.sheet ? sheetNames[plan.sheet] : "Choose a sheet"}</a
              >
            </dd>
          </div>
        {/if}
        <div>
          <dt><Layers size={17} />Track</dt>
          <dd>{tracks[plan.track]}</dd>
        </div>
        {#if plan.track !== "design"}<div>
            <dt><Target size={17} />Topic</dt>
            <dd>{plan.topic || "All topics"}</dd>
          </div>
          <div>
            <dt><Gauge size={17} />Difficulty</dt>
            <dd>{plan.difficulty || "Any level"}</dd>
          </div>{/if}
      </dl>
    </aside>
    <ReviewGuide />
  </div>
</div>

<style>
  .hero {
    display: grid;
    grid-template-columns: 1fr 47%;
    align-items: center;
    gap: 12px;
    padding: 42px 0 40px;
  }
  h1 {
    margin: 12px 0 10px;
    font-size: clamp(2.55rem, 4.5vw, 3.68rem);
    font-weight: 560;
  }
  .hero p {
    color: var(--muted);
    font-size: 1.02rem;
  }
  .hero p span {
    margin: 0 6px;
  }
  .hero .button {
    margin-top: 24px;
    gap: 22px;
    padding-inline: 23px;
  }
  .columns {
    display: grid;
    grid-template-columns: minmax(0, 2fr) minmax(320px, 1fr);
    gap: clamp(32px, 5vw, 72px);
    align-items: start;
  }
  .sidebar {
    display: grid;
    gap: 16px;
  }
  .session {
    min-width: 0;
  }
  .session section + section {
    margin-top: 34px;
  }
  .session h2 {
    display: flex;
    align-items: center;
    gap: 9px;
  }
  .count {
    background: #edece6;
    color: var(--muted);
    font-weight: 620;
    font-size: 0.82rem;
    border-radius: 20px;
    min-width: 26px;
    padding: 3px 8px;
    text-align: center;
  }
  #due .count {
    background: var(--pale);
    color: var(--blue);
  }
  .backlog {
    margin-top: 16px;
  }
  .backlog summary {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    min-height: 46px;
    padding: 10px 14px;
    border-radius: 9px;
    background: var(--pale);
    color: var(--blue);
    font-size: 0.92rem;
    font-weight: 620;
    list-style: none;
    cursor: pointer;
  }
  .backlog summary:hover {
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .backlog summary::-webkit-details-marker {
    display: none;
  }
  .backlog:not([open]) .hide,
  .backlog[open] .show {
    display: none;
  }
  .backlog[open] summary :global(svg) {
    transform: rotate(180deg);
  }
  .caught {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    background: var(--mint);
    color: var(--green);
    margin-bottom: 24px;
    font-weight: 590;
    font-size: 0.9rem;
    padding: 13px 16px;
    border-radius: 10px;
  }
  .heading {
    min-height: 52px;
    border-bottom: 1px solid var(--line);
    padding-bottom: 12px;
  }
  .explainer {
    display: flex;
    align-items: center;
    gap: 9px;
    margin-top: 21px;
    color: var(--muted);
    font-size: 0.875rem;
  }
  aside {
    padding: 20px 24px 24px;
  }
  aside h2 {
    font-size: 1.14rem;
  }
  .progress {
    font-size: 0.9rem;
    margin-top: 15px;
    color: var(--muted);
  }
  .progress strong {
    color: var(--ink);
  }
  .meter {
    height: 7px;
    border-radius: 6px;
    background: #ebedea;
    overflow: hidden;
    margin: 10px 0 18px;
  }
  .meter div {
    height: 100%;
    background: var(--blue);
  }
  .week {
    display: flex;
    justify-content: space-between;
    gap: 2px;
    margin-bottom: 20px;
  }
  .week div {
    display: grid;
    gap: 6px;
    justify-items: center;
    color: var(--muted);
    font-size: 0.78rem;
    font-weight: 550;
  }
  .week b {
    width: 29px;
    aspect-ratio: 1;
    display: grid;
    place-items: center;
    font-size: 0.85rem;
    border-radius: 50%;
    font-weight: 520;
    color: var(--ink);
  }
  .week .now,
  .week .now b {
    color: var(--blue);
    font-weight: 710;
  }
  .week .now b {
    background: var(--pale);
    box-shadow: inset 0 0 0 1.5px var(--blue);
  }
  .week .active b {
    color: white;
    background: var(--blue);
  }
  dl {
    font-size: 0.88rem;
    display: grid;
    gap: 16px;
    padding-top: 20px;
  }
  dl div,
  dt {
    display: flex;
    align-items: center;
    gap: 9px;
  }
  dl div {
    justify-content: space-between;
  }
  dt {
    color: var(--muted);
  }
  dd {
    font-weight: 560;
    text-align: right;
  }
  @media (max-width: 1023px) {
    .columns {
      grid-template-columns: 1fr;
    }
    .hero {
      grid-template-columns: 1fr 42%;
      padding-block: 34px;
    }
    .hero p {
      font-size: 0.94rem;
    }
    .week {
      max-width: 400px;
      margin-inline: auto;
    }
    .sidebar {
      max-width: 560px;
      width: 100%;
    }
  }
  @media (max-width: 700px) {
    .hero {
      position: relative;
      display: block;
      padding: 30px 0 38px;
    }
    .art {
      position: absolute;
      width: min(43%, 170px);
      bottom: 25px;
      right: 0;
      z-index: -1;
    }
    .hero .button {
      padding: 12px 17px;
      gap: 10px;
      margin-top: 22px;
      font-size: 0.91rem;
    }
    .hero p {
      font-size: 0.9rem;
    }
    .hero p span {
      margin: 0 3px;
    }
    .caught {
      font-size: 0.82rem;
      padding: 10px 12px;
      gap: 6px;
    }
    .heading {
      min-height: 42px;
    }
    .explainer {
      align-items: flex-start;
      font-size: 0.82rem;
    }
    h1 {
      font-size: 2.36rem;
    }
    .eyebrow {
      font-size: 0.86rem;
    }
  }
  @media (max-width: 400px) {
    .art {
      width: 40%;
      bottom: 33px;
    }
    .hero p {
      font-size: 0.84rem;
    }
    .week b {
      width: 26px;
    }
    .hero .button {
      padding-inline: 13px;
    }
  }
</style>
