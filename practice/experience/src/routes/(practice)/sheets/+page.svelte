<script lang="ts">
  import RowIcon from "#lib/design/RowIcon.svelte";
  import { brandName } from "#lib/design/brand.ts";
  import BookOpen from "@lucide/svelte/icons/book-open";
  import Bookmark from "@lucide/svelte/icons/bookmark";
  import Layers from "@lucide/svelte/icons/layers";
  import Route from "@lucide/svelte/icons/route";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Check from "@lucide/svelte/icons/check";
  import Search from "@lucide/svelte/icons/search";
  import Repeat2 from "@lucide/svelte/icons/repeat-2";
  import CalendarDays from "@lucide/svelte/icons/calendar-days";
  import { enhance } from "$app/forms";
  import { goto } from "$app/navigation";
  import { calendar } from "#lib/areas/dates.ts";
  import { sheetURL, exerciseURL } from "#lib/areas/sheets/navigation.ts";
  import type { PageProps } from "./$types";
  let { data, form }: PageProps = $props();
  const books = [Bookmark, BookOpen, Layers, Route];
  let pending = $state("");

  let query = $derived(data.available ? data.from.split("?")[1] : "");
  let nextTopic = $derived(
    data.available
      ? data.topics[data.topics.findIndex((t) => t.name === data.topic) + 1]
      : null,
  );
</script>

<svelte:head
  ><title
    >{data.available ? data.sheet.name : "Practice sheets"} · {brandName}</title
  ></svelte:head
>
{#if data.available}
  {@const sheet = data.sheet}
  {@const percent = Math.round((100 * sheet.solved) / sheet.total)}
  {@const following = data.plan.sheet === sheet.code}
  {@const queue = data.reviewQueue}
  <section
    class="review-strip"
    class:ready={!!queue?.due}
    aria-label="Today’s practice"
  >
    <div class="review-symbol"><Repeat2 size={23} /></div>
    <div class="review-copy">
      {#if queue?.due && queue.first}
        <h2>{queue.due} {queue.due === 1 ? "review" : "reviews"} due</h2>
        <p>Up next · {queue.first.title}</p>
      {:else if queue?.first}
        <h2>Reviews up to date</h2>
        <p>Next review on {calendar(queue.first.due)} · {queue.first.title}</p>
      {:else}
        <h2>Today’s practice</h2>
        <p>Mark a problem solved to review it in three days.</p>
      {/if}
    </div>
    <div class="review-actions">
      <a href="/today" class="text-link"
        >View Today <ChevronRight size={16} /></a
      >
      {#if queue?.due && queue.first}
        <a class="button" href={exerciseURL(queue.first.id, "/today")}
          >Start review <ArrowRight size={17} /></a
        >
      {/if}
    </div>
  </section>
  <div class="workspace">
    <aside>
      <h2>My sheets</h2>
      <nav aria-label="Practice sheets">
        {#each data.sheets as other, i}
          {@const Icon = books[i] ?? BookOpen}
          <a
            href={sheetURL(other.code)}
            aria-current={sheet.code === other.code ? "page" : undefined}
          >
            <span class="book"><Icon size={19} strokeWidth={1.85} /></span>
            <span class="meta">
              <strong>{other.name}</strong>
              <span class="info">{other.solved} / {other.total} solved</span>
              <span class="bar"
                ><span style:width={(other.solved / other.total) * 100 + "%"}
                ></span></span
              >
            </span>
          </a>
        {/each}
      </nav>
      <a href="/account" class="queue"
        ><CalendarDays size={18} />Edit plan<ChevronRight size={15} /></a
      >
    </aside>
    <section class="sheet" aria-label="Sheet progress">
      <form method="GET" action="/sheets" class="mobile-select">
        <select
          aria-label="Switch sheets"
          name="sheet"
          value={sheet.code}
          onchange={(event) => goto(sheetURL(event.currentTarget.value))}
        >
          {#each data.sheets as other}<option value={other.code}
              >{other.name} · {other.solved}/{other.total}</option
            >{/each}
        </select><noscript><button class="text-link">Switch</button></noscript>
      </form>
      <div class="sheet-head">
        <div>
          <div class="eyebrow">
            <BookOpen size={17} />DSA sheets <span>·</span>
            {data.topics.length} topics
          </div>
          <h1>{sheet.name}</h1>
        </div>
        {#if data.next}
          <a
            class="button"
            class:secondary={!!queue?.due}
            href={exerciseURL(data.next, data.from)}
          >
            {sheet.solved ? "Continue sheet" : "Start sheet"}<ArrowRight
              size={18}
            />
          </a>
        {/if}
      </div>
      <div class="summary">
        <strong>{sheet.solved} / {sheet.total} solved</strong>
        <div
          class="bar"
          role="progressbar"
          aria-label="Sheet progress"
          aria-valuenow={sheet.solved}
          aria-valuemin="0"
          aria-valuemax={sheet.total}
        >
          <span style:width={(sheet.solved / sheet.total) * 100 + "%"}></span>
        </div>
        <span>{percent}%</span>
        {#if sheet.due}<a href={sheetURL(sheet.code, "*", "due")}
            >{sheet.due} due here</a
          >{/if}
      </div>
      <div class="source">
        {#if following}
          <span
            ><Check size={16} />In your daily plan{data.plan.topic
              ? " · " + data.plan.topic
              : ""}</span
          >
          <a href="/today">Go to Today <ArrowRight size={15} /></a>
        {:else}
          <form method="POST" action="?/follow">
            <input type="hidden" name="sheet" value={sheet.code} />
            <button class="text-link"
              ><CalendarDays size={16} />Use for Today</button
            >
          </form>
          <span class="hint">Coding only, in sheet order after reviews.</span>
        {/if}
        <a class="mobile-edit" href={"/account?sheet=" + sheet.code}
          >Edit plan</a
        >
      </div>
      {#if form?.message}<div role="alert" class="alert">
          {form.message}
        </div>{/if}
      {#if form?.due}<div role="status" class="notice">
          Solved. Next review on {calendar(form.due)}. Progress updated across
          linked sheets.
        </div>{/if}
      {#key data.from}
        <form class="tools" action="/sheets" method="GET">
          <input type="hidden" name="sheet" value={sheet.code} />
          <select
            name="topic"
            value={data.topic}
            aria-label="Topic"
            onchange={(event) => event.currentTarget.form?.requestSubmit()}
          >
            <option value="*">All topics · {sheet.solved}/{sheet.total}</option>
            {#each data.topics as topic}<option value={topic.name}
                >{topic.name} · {topic.solved}/{topic.total}</option
              >{/each}
          </select>
          <label class="search"
            ><Search size={17} /><input
              type="search"
              placeholder="Find a problem"
              name="q"
              aria-label="Find a problem"
              value={data.q}
              maxlength="120"
            /></label
          >
          <select
            aria-label="Progress filter"
            name="status"
            value={data.status}
            onchange={(event) => event.currentTarget.form?.requestSubmit()}
          >
            <option value="">All statuses</option><option value="todo"
              >Unsolved</option
            ><option value="solved">Solved</option><option value="due"
              >Due now</option
            >
          </select>
          <button class="button secondary">Apply</button>
        </form>
      {/key}
      <div class="problems">
        <div class="head grid">
          <span></span><span>Problem</span><span>Difficulty</span><span
            >Next review</span
          ><span>Notes</span>
        </div>
        {#each data.rows as row (row.position)}
          {@const href = exerciseURL(row.id, data.from)}
          {@const ready = row.due && row.due <= data.today}
          <div class="grid problem" class:recorded={form?.id === row.id}>
            {#if row.solved}
              <a class="mark" {href} aria-label={"Solved · " + row.title}
                ><span class="checked"><Check size={14} strokeWidth={3} /></span
                ></a
              >
            {:else if row.due && !ready}
              <a class="mark" {href} aria-label={"Tried · " + row.title}
                ><Repeat2 size={18} /></a
              >
            {:else}
              <form
                method="POST"
                action={"?/complete&" + query}
                use:enhance={() => {
                  pending = row.id;
                  return async ({ update }) => {
                    try {
                      await update({ reset: false });
                    } finally {
                      pending = "";
                    }
                  };
                }}
              >
                <input type="hidden" name="id" value={row.id} /><input
                  type="hidden"
                  name="request"
                  value={row.request}
                /><input type="hidden" name="version" value={row.version} />
                <button
                  class="mark"
                  aria-label={"Mark solved · " + row.title}
                  disabled={!!pending}
                  title="Mark solved"
                  ><span>{pending === row.id ? "…" : ""}</span></button
                >
              </form>
            {/if}
            <div class="problem-name">
              <a {href}>{row.title}</a>
              {#if data.topic === "*"}<small>{row.section}</small>{/if}
              {#if row.shared.length}<span class="shared"
                  ><RowIcon name="shared" size={13} />{row.shared.join(
                    " · ",
                  )}</span
                >{/if}
            </div>
            <span class={"badge level " + row.difficulty}>{row.difficulty}</span
            >
            <div class="date">
              {#if ready}<a {href} class="badge amber"
                  >{row.due < data.today
                    ? "Overdue"
                    : row.solved
                      ? "Due today"
                      : "Retry today"}</a
                >
              {:else if row.due}{row.solved ? "" : "Retry "}{calendar(row.due)}
              {:else if row.solved}Maintenance{:else}<span class="dash">—</span
                >{/if}
            </div>
            <a
              href={href + "#notes"}
              class="icon-button note"
              class:has-note={row.note}
              aria-label={"Notes for " + row.title}
              ><RowIcon name="note" size={18} /></a
            >
          </div>
        {:else}
          <div class="empty">
            <h3>No matching problems</h3>
            <p class="muted">Try another topic or clear the filters.</p>
            <a class="text-link" href={sheetURL(sheet.code, "*")}
              >Show the full sheet</a
            >
          </div>
        {/each}
      </div>
      <div class="pagination">
        <span
          >{data.total > 20
            ? (data.page - 1) * 20 +
              1 +
              "–" +
              ((data.page - 1) * 20 + data.rows.length) +
              " of "
            : ""}{data.total}
          {data.total === 1 ? "entry" : "entries"}</span
        >
        {#if data.page > 1}<a
            class="text-link"
            href={sheetURL(
              sheet.code,
              data.topic,
              data.status,
              data.q,
              data.page - 1,
            )}>Previous</a
          >{/if}
        {#if data.page < data.pages}<a
            class="text-link"
            href={sheetURL(
              sheet.code,
              data.topic,
              data.status,
              data.q,
              data.page + 1,
            )}>Next <ArrowRight size={16} /></a
          >
        {:else if nextTopic && data.topic !== "*"}<a
            class="text-link"
            href={sheetURL(sheet.code, nextTopic.name)}
            >{nextTopic.name}<ArrowRight size={16} /></a
          >{/if}
      </div>
    </section>
  </div>
{:else}
  <section class="empty">
    <h1>Sheets are unavailable</h1>
    <p>Import the practice catalog to load the four DSA sheets.</p>
    <a href="/today">Back to Today</a>
  </section>
{/if}

<style>
  .review-strip {
    margin-top: 26px;
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 15px;
    background: var(--surface);
    border: 1px solid var(--line);
    border-radius: 14px;
    padding: 16px 22px;
  }
  .review-strip.ready {
    background: var(--pale);
    border-color: #ccd9ff;
  }
  .review-symbol {
    display: grid;
    place-items: center;
    background: var(--pale);
    color: var(--blue);
    width: 44px;
    height: 44px;
    border-radius: 12px;
  }
  .ready .review-symbol {
    background: var(--surface);
  }
  .review-copy h2 {
    font-size: 1.08rem;
  }
  .review-copy p {
    color: var(--muted);
    font-size: 0.91rem;
    margin-top: 3px;
    overflow-wrap: anywhere;
  }
  .review-actions {
    display: flex;
    align-items: center;
    gap: 24px;
    font-size: 0.93rem;
  }
  .review-actions a {
    gap: 6px;
  }
  .workspace {
    display: grid;
    grid-template-columns: 244px minmax(0, 1fr);
    gap: 50px;
    padding-top: 32px;
    align-items: start;
  }
  aside h2 {
    font-size: 1.1rem;
    margin: 0 0 18px 12px;
  }
  aside nav {
    display: grid;
    gap: 6px;
    margin-bottom: 19px;
    border-bottom: 1px solid var(--line);
    padding-bottom: 20px;
  }
  aside nav a,
  .queue {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 15px 13px;
    text-decoration: none;
    color: var(--ink);
    border-radius: 11px;
  }
  aside a:hover {
    background: #f0f0eb;
  }
  aside nav a[aria-current] {
    color: var(--blue);
    background: var(--pale);
  }
  .queue {
    color: var(--muted);
    font-size: 0.92rem;
    align-items: center;
    padding-block: 11px;
    font-weight: 530;
  }
  .queue :global(svg:last-child) {
    margin-left: auto;
  }
  .book {
    margin-top: 2px;
  }
  .meta {
    display: grid;
    flex: 1;
    gap: 4px;
    min-width: 0;
  }
  .meta strong {
    font-size: 0.99rem;
    font-weight: 640;
    letter-spacing: -0.018em;
  }
  .info {
    font-size: 0.82rem;
    color: var(--muted);
  }
  .bar {
    display: block;
    border-radius: 6px;
    height: 6px;
    overflow: hidden;
    background: #e1e4e3;
  }
  .meta .bar {
    margin-top: 6px;
    height: 5px;
  }
  .meta .bar span {
    background: #788895;
  }
  [aria-current] .bar {
    background: #d2dcf5;
  }
  .bar span,
  [aria-current] .bar span {
    display: block;
    height: 100%;
    background: var(--blue);
    border-radius: 6px;
  }
  .sheet {
    min-width: 0;
  }
  .sheet-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }
  .sheet-head .button {
    gap: 20px;
  }
  .eyebrow {
    font-size: 0.875rem;
    gap: 8px;
  }
  h1 {
    font-size: clamp(2rem, 3.6vw, 2.85rem);
    margin: 9px 0 0;
  }
  .summary {
    display: flex;
    gap: 14px;
    align-items: center;
    margin: 19px 0 0;
    color: var(--muted);
    font-size: 0.94rem;
  }
  .summary strong {
    color: var(--ink);
    font-weight: 620;
  }
  .summary .bar {
    height: 8px;
    max-width: 300px;
    flex: 1;
  }
  .source {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 12px;
    font-size: 0.88rem;
    color: var(--muted);
    margin: 7px 0 16px;
    min-height: 44px;
  }
  .source a,
  .source span {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .source a {
    font-weight: 620;
    text-decoration: none;
    min-height: 44px;
  }
  .source a.mobile-edit,
  .mobile-select {
    display: none;
  }
  .tools {
    display: grid;
    grid-template-columns: minmax(135px, 1.2fr) minmax(130px, 1fr) 146px auto;
    gap: 10px;
    margin-bottom: 16px;
  }
  .tools :is(select, input, .button),
  .mobile-select select {
    font-size: 0.91rem;
    min-height: 44px;
    padding: 9px 11px;
    border-color: #a5afb2;
  }
  .search {
    position: relative;
  }
  .search :global(svg) {
    position: absolute;
    left: 12px;
    top: 14px;
    color: var(--muted);
  }
  .tools .search input {
    padding-left: 36px;
  }
  .problems {
    border: 1px solid var(--line);
    border-radius: 12px;
    background: white;
    overflow: hidden;
  }
  .grid {
    display: grid;
    grid-template-columns: 44px minmax(0, 1fr) 105px 112px 44px;
    align-items: center;
    gap: 9px;
    padding: 9px 15px 9px 10px;
  }
  .head {
    background: #f3f4f1;
    font-size: 0.82rem;
    color: var(--muted);
    font-weight: 580;
    padding-block: 13px;
  }
  .problem {
    border-top: 1px solid var(--line);
    min-height: 70px;
  }
  .problem:hover {
    background: #fcfcfa;
  }
  .problem.recorded {
    background: #f3fbf7;
  }
  .problem-name {
    display: grid;
    gap: 4px;
    justify-items: start;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .problem-name a {
    color: var(--ink);
    text-decoration: none;
    font-size: 0.98rem;
    font-weight: 600;
    line-height: 1.35;
  }
  .problem-name a:hover,
  .source a:hover {
    color: var(--blue);
    text-decoration: underline;
  }
  .shared {
    color: var(--muted);
    font-size: 0.78rem;
    display: flex;
    align-items: center;
    gap: 5px;
  }
  .mark {
    width: 44px;
    min-height: 44px;
    display: grid;
    place-items: center;
    color: var(--blue);
    text-decoration: none;
  }
  .mark span {
    width: 19px;
    height: 19px;
    border: 1.5px solid var(--outline);
    border-radius: 5px;
    display: grid;
    place-items: center;
  }
  .mark:hover span {
    border-color: var(--blue);
    background: var(--pale);
  }
  .mark .checked,
  .mark:hover .checked {
    color: white;
    border-color: var(--green);
    background: var(--green);
  }
  .level {
    justify-self: start;
  }
  .date,
  .pagination {
    color: var(--muted);
    font-size: 0.88rem;
  }
  .date a {
    text-decoration: none;
  }
  .note {
    color: var(--muted);
  }
  .note.has-note {
    color: var(--blue);
    background: var(--pale);
  }
  .pagination {
    display: flex;
    gap: 18px;
    align-items: center;
    flex-wrap: wrap;
    margin-top: 9px;
  }
  .pagination span {
    margin-right: auto;
  }
  .notice,
  .alert {
    margin-bottom: 14px;
  }
  @media (max-width: 1060px) {
    .workspace {
      grid-template-columns: 206px minmax(0, 1fr);
      gap: 28px;
    }
    .grid {
      grid-template-columns: 44px minmax(0, 1fr) 85px 95px 44px;
      gap: 6px;
    }
    .tools {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) 124px auto;
    }
  }
  @media (max-width: 925px) {
    .workspace {
      display: block;
      padding-top: 24px;
    }
    aside {
      display: none;
    }
    .mobile-select {
      display: flex;
      justify-content: space-between;
      gap: 16px;
      margin-bottom: 23px;
    }
    .mobile-select select {
      max-width: 320px;
    }
    .source a.mobile-edit {
      display: inline-flex;
      margin-left: auto;
    }
  }
  @media (max-width: 655px) {
    .review-strip {
      margin-top: 18px;
      grid-template-columns: auto 1fr;
      gap: 6px 12px;
      padding: 14px 15px 9px;
    }
    .review-symbol {
      width: 38px;
      height: 38px;
      align-self: start;
    }
    .review-copy p {
      font-size: 0.84rem;
    }
    .review-actions {
      grid-column: 2;
      gap: 12px;
      font-size: 0.87rem;
    }
    .ready .review-actions {
      grid-column: 1/-1;
      justify-content: space-between;
      margin: 6px 0;
    }
    .review-actions .button {
      padding: 10px 13px;
      min-height: 44px;
      font-size: 0.89rem;
    }
    .grid {
      grid-template-columns: 39px auto 1fr 41px;
      gap: 6px 8px;
      padding: 13px 6px 13px 2px;
    }
    .head,
    .source .hint,
    .dash {
      display: none;
    }
    .problem-name {
      grid-column: 2/4;
      grid-row: 1;
    }
    .problem-name a {
      font-size: 0.94rem;
    }
    .grid > .mark,
    .grid > form {
      grid-row: 1/3;
      grid-column: 1;
      align-self: start;
    }
    .note {
      grid-row: 1/3;
      grid-column: 4;
    }
    .level {
      grid-column: 2;
      grid-row: 2;
    }
    .date {
      grid-column: 3;
      grid-row: 2;
      font-size: 0.8rem;
    }
    .date a {
      font-size: 0.76rem;
    }
    .sheet-head .button {
      min-height: 44px;
      padding: 10px 14px;
      gap: 11px;
      font-size: 0.88rem;
    }
    .tools {
      grid-template-columns: minmax(0, 1fr) auto;
      gap: 9px;
    }
    .tools select:last-of-type {
      grid-column: 2;
      grid-row: 1;
      max-width: 122px;
    }
    .tools .search {
      grid-column: 1;
      grid-row: 2;
    }
    .tools .button {
      grid-column: 2;
      grid-row: 2;
    }
    .summary {
      font-size: 0.86rem;
      gap: 9px;
    }
    .source {
      font-size: 0.84rem;
      gap: 9px;
      margin-bottom: 12px;
    }
    .shared {
      font-size: 0.74rem;
    }
    .sheet-head {
      gap: 12px;
    }
    .eyebrow {
      font-size: 0.82rem;
    }
  }
</style>
