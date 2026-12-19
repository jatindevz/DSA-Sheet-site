<script lang="ts">
  import { brandName } from "#lib/design/brand.ts";
  import { reviewDays } from "#lib/areas/agenda/intervals.ts";
  import Recommendations from "#lib/design/Recommendations.svelte";
  import { exerciseURL } from "#lib/areas/sheets/navigation.ts";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import ExternalLink from "@lucide/svelte/icons/external-link";
  import CalendarCheck from "@lucide/svelte/icons/calendar-check";
  import NotebookPen from "@lucide/svelte/icons/notebook-pen";
  import { calendar } from "#lib/areas/dates.ts";
  import { enhance } from "$app/forms";
  import { beforeNavigate } from "$app/navigation";
  import type { PageProps } from "./$types";
  let { data, form }: PageProps = $props();
  let isDesign = $derived(data.item.kind === "design");
  let provider = $derived(
    data.url ? new URL(data.url).hostname.replace(/^www[.]/, "") : "",
  );
  let providerName = $derived(
    (
      {
        "leetcode.com": "LeetCode",
        "geeksforgeeks.org": "GeeksforGeeks",
        "spoj.com": "SPOJ",
        "hackerearth.com": "HackerEarth",
        "hackerrank.com": "HackerRank",
        "baeldung.com": "Baeldung",
      } as Record<string, string>
    )[provider] ?? provider,
  );
  let search = $derived(data.url.includes("/?s="));
  let fromSheet = $derived(data.back.startsWith("/sheets"));
  let nextReview = $derived(
    data.reviewQueue?.due && data.reviewQueue.first?.id !== data.item.id
      ? data.reviewQueue.first
      : undefined,
  );
  let review = $derived(
    data.progress.solved &&
      data.progress.streak < reviewDays.length &&
      data.progress.due <= data.today,
  );
  let waiting = $derived(data.progress.due > data.today);
  let saving = $state("");
  let dirty = $state(false);
  const label = (day: string) =>
    calendar(day, { month: "long", day: "numeric", year: "numeric" });
  beforeNavigate(({ cancel }) => {
    if (dirty && !confirm("Discard your unsaved note?")) cancel();
  });
</script>

<svelte:head><title>{data.item.title} · {brandName}</title></svelte:head>
{#key data.item.id}
  <a class="text-link back" href={data.back}
    ><ArrowLeft size={17} />
    {fromSheet
      ? "Sheets"
      : data.back.startsWith("/history")
        ? "History"
        : data.back.startsWith("/explore")
          ? "Explore"
          : "Today"}</a
  >
  <div class="layout">
    <section class="main stack">
      <div class="row">
        {#if isDesign}<span class="badge violet">System design</span><small
            >Chapter {data.item.chapter}</small
          >
        {:else}<span class={"badge " + data.item.difficulty}
            >{data.item.difficulty}</span
          ><small>{data.item.topics.join(" · ") || "Coding"}</small>{/if}
      </div>
      <h1>{data.item.title}</h1>
      {#if review}
        <div class="recall">
          <h2>Try it from memory</h2>
          <p>
            {isDesign
              ? "Sketch the architecture. Which bottlenecks and trade-offs would you explain?"
              : "Describe your approach and its time and space complexity before looking at your notes."}
          </p>
          <small>Last practiced {label(data.progress.last)}</small>
        </div>
      {/if}
      {#if !isDesign}
        <p class="muted">
          {#if search}This entry has a search link. Choose the matching exercise
            on {providerName}, then return to record your result.
          {:else if data.item.difficulty === "Reading"}Read this guide on {providerName},
            then return to record your progress.
          {:else}Work through the problem on {providerName}, then come back here
            to record your result.{#if provider === "leetcode.com"}{" "}Some
              problems may require a LeetCode subscription.{/if}{/if}
        </p>
        <a
          class="button launch"
          target="_blank"
          rel="noreferrer"
          href={data.url}
          >{search ? "Search" : "Open"} on {providerName}
          <ExternalLink size={17} /></a
        >
      {/if}
      <details
        open={!review || form?.draft !== undefined || !!form?.savedNote}
        id="notes"
        class="notes panel"
      >
        <summary
          ><NotebookPen size={19} />{review
            ? "Reveal private notes"
            : "Private notes"}</summary
        >
        <form
          method="POST"
          action={"?/note&from=" + encodeURIComponent(data.back)}
          class="stack"
          use:enhance={() => {
            saving = "note";
            return async ({ result, update }) => {
              saving = "";
              if (result.type === "success") dirty = false;
              // A conflict must render inline without triggering the unsaved
              // draft navigation guard or replacing the original sheet URL.
              await update({ reset: false, navigate: false });
            };
          }}
        >
          {#if form?.conflict}<div>
              <h3>Latest saved note</h3>
              <p class="saved">{form.conflict.note || "Empty note"}</p>
            </div>{/if}
          <input
            type="hidden"
            name="version"
            value={form?.conflict?.version ?? data.noteVersion}
          />
          <textarea
            name="body"
            aria-label="Private notes"
            rows={isDesign ? 5 : 6}
            maxlength="8000"
            placeholder={isDesign
              ? "What trade-offs would you make?"
              : "Capture your approach, edge cases, or a hint for next time…"}
            value={form?.draft ?? data.note}
            oninput={() => (dirty = true)}
          ></textarea>
          {#if form?.draft !== undefined}<p class="alert" role="alert">
              {form.message}
            </p>{/if}
          <div class="row">
            <button class="button secondary" disabled={!!saving}
              >{saving === "note"
                ? "Saving…"
                : form?.conflict
                  ? "Replace saved note"
                  : "Save note"}</button
            >
            {#if form?.savedNote && !dirty}<small role="status"
                >Note saved</small
              >{:else}<small>Notes don’t change your schedule.</small>{/if}
          </div>
        </form>
        {#if data.importedNotes.length}
          <section class="imported stack" aria-label="Guest notes">
            <h3>
              {data.importedNotes.length === 1
                ? "Note from guest practice"
                : "Notes from guest practice"}
            </h3>
            {#each data.importedNotes as note}
              <p class="saved">{note}</p>
            {/each}
          </section>
        {/if}
      </details>
      {#if isDesign}
        <details class="chapter" open={!review}>
          <summary>{review ? "Reveal chapter" : "Chapter reading"}</summary>
          <article>{@html data.body}</article>
        </details>
      {/if}
    </section>
    <aside>
      <section id="response" class="panel stack">
        {#if form?.message && form.draft === undefined}<p
            class="alert"
            role="alert"
          >
            {form.message}
          </p>{/if}
        {#if waiting || form?.saved}
          <h2 class="row">
            <CalendarCheck color="var(--green)" size={21} />{form?.saved
              ? "Result saved"
              : "Scheduled"}
          </h2>
          <p role="status">
            {#if data.progress.due}Your next {data.progress.solved
                ? "review"
                : "attempt"} is on
              <strong
                ><time datetime={data.progress.due}
                  >{label(data.progress.due)}</time
                ></strong
              >.{:else}Four unaided recalls complete. This exercise is now in
              maintenance.{/if}
          </p>
          {#if nextReview}
            <a class="button" href={exerciseURL(nextReview.id, "/today")}>
              Next review <ArrowRight size={17} />
            </a>
          {:else if form?.nextPractice}
            <a class="button" href={"/practice/" + form.nextPractice}>
              Start new practice <ArrowRight size={17} />
            </a>
          {:else}
            <a href={data.back} class="button"
              >Back to {fromSheet
                ? "sheet"
                : data.back.startsWith("/explore")
                  ? "Explore"
                  : data.back.startsWith("/history")
                    ? "History"
                    : "Today"}
              <ArrowRight size={17} /></a
            >
          {/if}
        {:else}
          <h2>
            {review
              ? "How did you recall it?"
              : data.progress.streak === reviewDays.length
                ? "In maintenance"
                : "Record a result"}
          </h2>
          <p class="muted small">
            {review
              ? "Choose the closest match to schedule your next review."
              : data.progress.streak === reviewDays.length
                ? "You completed four unaided reviews. You can bring this exercise back into rotation."
                : "Choose how it went to set your next practice date."}
          </p>
          <form
            method="POST"
            action={"?/record&from=" + encodeURIComponent(data.back)}
            class="choices"
            use:enhance={() => {
              saving = "record";
              return async ({ update }) => {
                saving = "";
                await update({ reset: false, navigate: false });
              };
            }}
          >
            {#if data.reviewQueue?.due === 1 && data.reviewQueue.first?.id === data.item.id && data.back.startsWith("/today")}
              <input name="finishReviews" type="hidden" value="1" />
            {/if}
            <input
              name="version"
              type="hidden"
              value={form?.retry?.version ?? data.progress.version}
            />
            <input
              name="request"
              type="hidden"
              value={form?.retry?.request ?? data.requestKey}
            />
            <fieldset disabled={!!saving}>
              {#if form?.retry}
                <button class="button" name="outcome" value={form.retry.outcome}
                  >Retry save</button
                >
              {:else if review}
                <button name="outcome" value="again"
                  >Again <span>Tomorrow</span></button
                >
                <button name="outcome" value="help"
                  >With help <span>In 3 days</span></button
                >
                <button name="outcome" value="unaided"
                  >Unaided <span
                    >{reviewDays[data.progress.streak + 1]
                      ? "In " + reviewDays[data.progress.streak + 1] + " days"
                      : "Maintenance"}</span
                  ></button
                >
              {:else if data.progress.streak === reviewDays.length}
                <button name="outcome" value="restart"
                  >Restart reviews <span>In 3 days</span></button
                >
              {:else}
                <button name="outcome" value="tried"
                  >Tried <span>Tomorrow</span></button
                >
                <button name="outcome" value="solved"
                  >{isDesign ? "Studied" : "Solved"}
                  <span>In 3 days</span></button
                >
              {/if}
            </fieldset>
          </form>
          {#if saving === "record"}<small role="status">Saving result…</small
            >{/if}
        {/if}
      </section>
      <Recommendations
        items={data.recommendations}
        current={data.item}
        back={data.back}
      />
    </aside>
    {#if isDesign}<a class="text-link end" href="#response"
        >Record your result ↑</a
      >{/if}
  </div>
{/key}

<style>
  :global(main):has(.layout) {
    padding-bottom: 28px;
  }
  .layout {
    display: grid;
    grid-template-columns: minmax(0, 2fr) minmax(300px, 1fr);
    align-items: start;
    gap: 48px;
  }
  .main {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  h1 {
    font-size: clamp(2rem, 4vw, 2.9rem);
    overflow-wrap: anywhere;
  }
  aside {
    display: grid;
    gap: 16px;
    min-width: 0;
  }
  @media (min-width: 901px) and (min-height: 780px) {
    aside {
      position: sticky;
      top: 20px;
    }
  }
  .recall {
    border-left: 3px solid var(--blue);
    padding: 4px 18px;
    display: grid;
    gap: 10px;
  }
  .launch {
    justify-self: start;
  }
  .choices fieldset {
    border: none;
    padding: 0;
    min-width: 0;
    display: grid;
    gap: 12px;
  }
  .choices button {
    border: 1px solid var(--outline);
    border-radius: 8px;
    padding: 14px;
    justify-content: space-between;
    color: var(--ink);
    text-align: left;
    gap: 4px;
    flex-wrap: wrap;
  }
  .choices button:hover {
    color: var(--blue);
    background: var(--pale);
    border-color: var(--blue);
  }
  .choices button span {
    color: var(--muted);
    font-weight: 450;
    font-size: 0.86rem;
  }
  summary {
    cursor: pointer;
    font-size: 1.08rem;
    font-weight: 620;
    min-height: 36px;
    line-height: 36px;
  }
  summary :global(svg) {
    vertical-align: middle;
    margin: 0 8px 2px 4px;
    color: var(--blue);
  }
  .notes {
    padding-block: 14px;
  }
  .notes form {
    gap: 12px;
    margin-top: 12px;
  }
  .imported {
    margin-top: 18px;
    padding-top: 16px;
    border-top: 1px solid var(--line);
    gap: 10px;
  }
  .imported .saved {
    padding: 12px 16px;
    border-radius: 8px;
    background: var(--pale);
  }
  .saved {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .chapter {
    margin-top: 12px;
    border-top: 1px solid var(--line);
    padding-top: 18px;
  }
  article {
    line-height: 1.72;
    max-width: 68ch;
    overflow-x: auto;
  }
  article :global(img) {
    display: block;
    max-width: 100%;
    max-height: 550px;
    object-fit: contain;
    margin: 24px auto;
    border-radius: 8px;
    background: white;
  }
  article :global(h2),
  article :global(h3) {
    margin: 28px 0 10px;
  }
  article :global(p),
  article :global(ul),
  article :global(ol) {
    margin: 12px 0;
  }
  article :global(hr) {
    border: none;
    border-top: 1px solid var(--line);
    margin: 24px 0;
  }
  article :global(pre) {
    white-space: pre-wrap;
    background: #edf0f5;
    padding: 14px;
    border-radius: 8px;
  }
  article :global(table) {
    display: block;
    overflow: auto;
  }
  .end {
    display: none;
  }
  @media (max-width: 900px) {
    .layout {
      grid-template-columns: 1fr;
      gap: 20px;
    }
    .main {
      display: contents;
    }
    aside {
      position: static;
      order: 1;
    }
    .notes {
      order: 2;
    }
    .chapter {
      order: 3;
    }
    .end {
      order: 4;
      display: inline-flex;
    }
    .choices button {
      min-height: 52px;
    }
  }
</style>
