<script lang="ts">
  let {
    name,
    size,
  }: {
    name: "code" | "design" | "next" | "repeat" | "note" | "shared";
    size: number;
  } = $props();
</script>

<svg aria-hidden="true" width={size} height={size} viewBox="0 0 24 24">
  <use href={"#row-" + name} />
</svg>
