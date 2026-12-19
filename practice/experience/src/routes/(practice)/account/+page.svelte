<script lang="ts">
  import { brandName } from "#lib/design/brand.ts";
  import ArrowLeft from "@lucide/svelte/icons/arrow-left";
  import { tracks } from "#lib/areas/dates.ts";
  import { enhance } from "$app/forms";
  import type { PageProps } from "./$types";
  let { data, form }: PageProps = $props();
  let initial = $derived(form?.plan ?? data.plan);
  let track = $derived(initial.track);
  let sheet = $derived(initial.sheet);
  let topics = $derived(
    sheet
      ? (data.sheets.find((s) => s.code === sheet)?.sections ?? [])
      : data.topics,
  );
  let saving = $state(false);
</script>

<svelte:head><title>Your plan · {brandName}</title></svelte:head>
<div class="narrow stack">
  <a class="text-link back" href="/today"><ArrowLeft size={18} />Today</a>
  <h1>Your daily plan</h1>
  <p class="muted">
    Choose what to practice next. Due reviews always come first, even if you
    change your focus.
  </p>
  <form
    class="panel stack"
    method="POST"
    action="?/save"
    use:enhance={() => {
      saving = true;
      return async ({ update }) => {
        saving = false;
        await update({ reset: false });
      };
    }}
  >
    {#if form?.message}<p role="alert" class="alert">{form.message}</p>{/if}
    <label
      >Practice track<select name="track" bind:value={track}
        >{#each Object.entries(tracks) as [key, label]}<option value={key}
            >{label}</option
          >{/each}</select
      ></label
    >
    <label
      >Coding source<select
        name="sheet"
        bind:value={sheet}
        disabled={track === "design"}
      >
        <option value="">General problem bank</option>
        {#each data.sheets as source}<option value={source.code}
            >{source.name}</option
          >{/each}
      </select></label
    >
    <div class="pair">
      <label
        >Coding topic<select
          name="topic"
          value={sheet === initial.sheet ? initial.topic : ""}
          disabled={track === "design"}
          ><option value="">All topics</option>{#each topics as topic}<option
              value={topic}>{topic}</option
            >{/each}</select
        ></label
      >
      <label
        >Difficulty<select
          name="difficulty"
          value={initial.difficulty}
          disabled={track === "design"}
          ><option value="">Any level</option><option>Easy</option><option
            >Medium</option
          ><option>Hard</option></select
        ></label
      >
    </div>
    <div class="pair">
      <label
        >Daily goal<select name="daily" value={initial.daily}
          >{#each Array(10) as _, i}<option value={i + 1}
              >{i + 1} {i === 0 ? "exercise" : "exercises"}</option
            >{/each}</select
        ></label
      >
      <label
        >Time zone<select name="zone" value={initial.zone}
          >{#each data.zones as zone}<option value={zone}
              >{zone.replaceAll("_", " ")}</option
            >{/each}</select
        ></label
      >
    </div>
    <small
      >Your plan refreshes at local midnight. Previous practice dates stay as
      recorded.</small
    >
    <div class="row">
      <button class="button" disabled={saving}
        >{saving ? "Saving…" : "Save plan"}</button
      ><a class="text-link" href="/today">Cancel</a>
    </div>
  </form>
  <h2>{data.local ? "Local learner" : "Account"}</h2>
  {#if data.local}
    <p class="muted">
      This development session belongs to this browser. Clearing the session
      cookie or letting it expire disconnects your practice history. No external
      account is linked.
    </p>
  {:else if !data.member}
    <p class="muted">
      You’re practicing as a guest. Your progress is linked to this browser for
      90 days. Clearing cookies removes access to it.
    </p>
    <p class="muted">
      Sign in to add this browser’s guest progress, notes and reviews to your
      account. Signing out starts a fresh guest session.
    </p>
    <div>
      <a class="button secondary" href="/auth/start?next=/account">Sign in</a>
    </div>
  {:else}
    {#if data.email}
      <div class="identity">
        <strong>{data.email}</strong>
        <p class="muted">
          Sign in with this email on another device to pick up your sheets,
          notes and review schedule.
        </p>
      </div>
    {/if}
    <form method="POST" action="?/logout">
      <button class="button secondary">Sign out</button>
    </form>
  {/if}
</div>

<style>
  .identity {
    overflow-wrap: anywhere;
  }
  .identity p {
    margin-top: 5px;
  }
  .pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
  }
  .back {
    justify-self: start;
    margin-bottom: 0;
  }
  .row {
    gap: 22px;
  }
  @media (max-width: 580px) {
    .pair {
      grid-template-columns: 1fr;
      gap: 16px;
    }
  }
</style>
