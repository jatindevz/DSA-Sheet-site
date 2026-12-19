<script lang="ts">
  import { brandName } from "#lib/design/brand.ts";
  import { page } from "$app/state";
  import { enhance } from "$app/forms";
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import MailCheck from "@lucide/svelte/icons/mail-check";
  import Landscape from "#lib/areas/agenda/Landscape.svelte";
  import type { PageProps } from "./$types";
  let { data, form }: PageProps = $props();
  let sending = $state(false);
</script>

<svelte:head><title>Sign in · {brandName}</title></svelte:head>
<div class="welcome">
  <section>
    <p class="eyebrow">Daily practice</p>
    <h1>Pick up where<br />you left off.</h1>
    <p class="intro">
      Keep your progress across all four DSA sheets, your notes and your next
      reviews together on every device.
    </p>
    <div class="scene"><Landscape /></div>
  </section>
  <section class="panel stack" aria-live="polite">
    {#if form?.email}
      <div class="seal"><MailCheck size={25} /></div>
      <h2>Check your inbox</h2>
      <p class="muted">
        We sent a sign-in link to <strong>{form.email}</strong>. Open the latest
        link in this browser to continue.
      </p>
      <a
        href={page.url.pathname + page.url.search}
        data-sveltekit-reload
        class="text-link">Use another email or resend</a
      >
    {:else}
      <h2>Sign in to {brandName}</h2>
      <p class="muted">
        Open the email link in this browser to sync across devices. Any guest
        progress, notes and reviews here will merge into your account.
      </p>
      {#if form?.message || data.notice}<p role="alert" class="alert">
          {form?.message || data.notice}
        </p>{/if}
      <form
        method="POST"
        class="stack"
        use:enhance={() => {
          sending = true;
          return async ({ update }) => {
            sending = false;
            await update({ reset: false });
          };
        }}
      >
        <label
          >Email address
          <input
            name="email"
            type="email"
            placeholder="you@example.com"
            autocomplete="email"
            required
            maxlength="254"
            autocapitalize="none"
            spellcheck="false"
          />
        </label>
        <button class="button" disabled={sending}
          >{sending ? "Sending link…" : "Email me a sign-in link"}
          <ArrowRight size={18} /></button
        >
      </form>
    {/if}
    <a href={data.next} class="text-link">Continue as guest</a>
  </section>
</div>

<style>
  .welcome {
    display: grid;
    grid-template-columns: minmax(0, 1.1fr) minmax(340px, 0.9fr);
    gap: clamp(48px, 8vw, 112px);
    align-items: center;
    max-width: 1020px;
    margin: clamp(50px, 10vh, 120px) auto;
  }
  section {
    min-width: 0;
  }
  .eyebrow {
    font-size: 0.79rem;
    letter-spacing: 0.13em;
    text-transform: uppercase;
    color: var(--blue);
    font-weight: 700;
    margin-bottom: 16px;
  }
  h1 {
    font-size: clamp(3rem, 5vw, 4.25rem);
    line-height: 1.04;
  }
  .intro {
    max-width: 435px;
    color: var(--muted);
    font-size: 1.09rem;
    line-height: 1.6;
    margin-top: 20px;
  }
  .scene {
    margin: 8px -12px -8px;
  }
  .panel {
    padding: clamp(26px, 3.25vw, 44px);
    gap: 18px;
    box-shadow: 0 8px 26px #172b3506;
  }
  h2 {
    font: 600 2.05rem/1.15 var(--serif);
    letter-spacing: -0.04em;
  }
  form {
    margin-top: 6px;
  }
  .seal {
    color: var(--green);
    border-radius: 14px;
    width: 48px;
    height: 48px;
    background: var(--mint);
    display: grid;
    place-items: center;
  }
  .text-link {
    font-size: 0.94rem;
  }
  strong {
    color: var(--ink);
    overflow-wrap: anywhere;
  }
  @media (max-width: 770px) {
    .welcome {
      grid-template-columns: 1fr;
      gap: 28px;
      margin: 34px auto;
      max-width: 465px;
    }
    h1 {
      font-size: 2.45rem;
    }
    .scene,
    .eyebrow {
      display: none;
    }
    .intro {
      font-size: 1rem;
      margin-top: 14px;
    }
    .panel {
      padding: 24px;
      gap: 14px;
    }
    h2 {
      font-size: 1.77rem;
    }
  }
</style>
