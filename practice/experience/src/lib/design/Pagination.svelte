<script lang="ts">
  import { page } from "$app/state";
  let { current, total }: { current: number; total: number } = $props();
  function link(n: number) {
    const u = new URL(page.url.href);
    u.searchParams.set("page", String(n));
    return u.pathname + u.search;
  }
</script>

{#if total > 25 || current > 1}
  <nav class="between" aria-label="Pages">
    {#if current > 1}<a class="text-link" href={link(current - 1)}>← Previous</a
      >{:else}<span></span>{/if}
    <span class="small muted">Page {current} of {Math.ceil(total / 25)}</span>
    {#if current * 25 < total}<a class="text-link" href={link(current + 1)}
        >Next →</a
      >{:else}<span></span>{/if}
  </nav>
{/if}

<style>
  nav {
    margin-top: 24px;
  }
</style>
