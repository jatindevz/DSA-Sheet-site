<script lang="ts">
  import { brandName } from "#lib/design/brand.ts";
  import { page } from "$app/state";
</script>

<svelte:head><title>Unable to open page · {brandName}</title></svelte:head>
<div class="empty">
  <h1>{page.status === 404 ? "Page unavailable" : "Something went wrong"}</h1>
  <p>{page.error?.message}</p>
  <div class="row">
    <a
      class="button"
      href={page.url.pathname + page.url.search}
      data-sveltekit-reload>Try again</a
    ><a class="text-link" href="/today">Back to Today</a>
  </div>
</div>
