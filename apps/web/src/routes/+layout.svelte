<script lang="ts">
  import { brandName } from "#lib/design/brand.ts";
  import "#lib/design/base.css";
  import RowIcons from "#lib/design/RowIcons.svelte";
  import { page } from "$app/state";
  import BookOpen from "@lucide/svelte/icons/book-open";
  import CalendarDays from "@lucide/svelte/icons/calendar-days";
  import Compass from "@lucide/svelte/icons/compass";
  import History from "@lucide/svelte/icons/history";
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
  let { children, data } = $props();
  const section = $derived(
    page.url.pathname.startsWith("/practice/")
      ? page.data.back?.split("?")[0] || "/today"
      : page.url.pathname,
  );
  const links = [
    { href: "/today", title: "Today", icon: CalendarDays },
    { href: "/sheets", title: "Sheets", icon: BookOpen },
    { href: "/explore", title: "Explore", icon: Compass },
    { href: "/history", title: "History", icon: History },
  ];
</script>

<a class="skip" href="#content">Skip to content</a>
<RowIcons />
<header>
  <div class="bar wrap">
    <a href="/" class="brand"
      ><img src="/mark.svg" alt="" width="36" height="36" />{brandName}</a
    >
    <nav
      aria-label="Main"
      data-sveltekit-preload-code="viewport"
      data-sveltekit-preload-data="hover"
    >
      {#each links as link}
        {@const due = link.href === "/today" ? (data.reviewQueue?.due ?? 0) : 0}
        <a
          href={link.href}
          aria-current={section === link.href ? "page" : undefined}
          aria-label={due
            ? "Today, " + due + (due === 1 ? " review due" : " reviews due")
            : undefined}
        >
          <link.icon size={18} strokeWidth={1.8} />{link.title}
          {#if due}
            <span class="due" aria-hidden="true">{due > 99 ? "99+" : due}</span>
          {/if}
        </a>
      {/each}
    </nav>
    {#if data.member || data.local}<a
        class="account"
        href="/account"
        data-sveltekit-preload-data="hover"
        aria-label="Account and practice plan"
        ><span>{data.local ? "L" : "R"}</span><ChevronDown size={16} /></a
      >
    {:else if page.url.pathname !== "/sign-in"}
      <a
        class="account"
        href={"/auth/start?next=" +
          encodeURIComponent(page.url.pathname + page.url.search)}>Sign in</a
      >
    {:else}
      <a class="account" href="/sheets">View sheets</a>
    {/if}
  </div>
</header>
<main id="content" class="wrap" data-sveltekit-preload-data="hover">
  {@render children()}
</main>

<style>
  .skip {
    position: fixed;
    top: -100px;
    background: white;
    z-index: 10;
    padding: 12px;
  }
  .skip:focus {
    top: 4px;
    left: 5px;
  }
  header {
    border-bottom: 1px solid var(--line);
    background: var(--paper);
  }
  .bar {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    min-height: 76px;
  }
  a {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--muted);
    text-decoration: none;
    font-weight: 550;
    min-height: 44px;
  }
  a:hover {
    color: var(--blue);
  }
  .brand {
    justify-self: start;
    color: var(--ink);
    font: 670 1.82rem/1 var(--serif);
    letter-spacing: -0.056em;
    gap: 9px;
  }
  nav {
    display: flex;
    align-self: stretch;
    gap: clamp(16px, 2.4vw, 34px);
  }
  nav a {
    border-bottom: 3px solid transparent;
    margin-bottom: -1px;
    padding: 3px 3px 0;
    font-size: 0.97rem;
  }
  nav a[aria-current] {
    border-color: var(--blue);
    color: var(--blue);
    font-weight: 660;
  }
  .due {
    background: var(--blue);
    color: white;
    min-width: 20px;
    padding: 2px 6px;
    border-radius: 1rem;
    text-align: center;
    font:
      700 0.76rem/1.35 "DM Sans Variable",
      sans-serif;
  }
  .account {
    justify-self: end;
  }
  .account span {
    width: 36px;
    height: 36px;
    background: #e4eafb;
    border: 1px solid #c9d5f6;
    color: #24439c;
    display: grid;
    place-items: center;
    border-radius: 50%;
    font-weight: 650;
  }
  @media (max-width: 920px) {
    .bar {
      grid-template-columns: 1fr auto;
      padding-top: 8px;
    }
    .brand {
      font-size: 1.55rem;
    }
    .brand img {
      width: 30px;
    }
    nav {
      grid-column: 1/-1;
      grid-row: 2;
      justify-content: space-between;
      gap: 16px;
      margin-top: 5px;
    }
    nav a {
      font-size: 0.9rem;
      gap: 6px;
      padding: 0 1px 6px;
    }
    .account span {
      width: 33px;
      height: 33px;
    }
  }
  @media (max-width: 580px) {
    nav {
      gap: 6px;
    }
    nav a {
      font-size: 0.84rem;
      gap: 4px;
    }
  }
  @media (max-width: 530px) {
    nav a :global(svg) {
      display: none;
    }
    nav a {
      gap: 3px;
      padding-inline: 0;
    }
    .due {
      padding: 2px 4px;
      min-width: 18px;
      font-size: 0.68rem;
    }
  }
  @media (max-width: 370px) {
    nav {
      gap: 3px;
    }
    nav a {
      font-size: 0.78rem;
    }
  }
</style>
