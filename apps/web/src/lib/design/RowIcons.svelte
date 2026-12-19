<script lang="ts">
  import CodeXml from "@lucide/svelte/icons/code-xml";
  import Network from "@lucide/svelte/icons/network";
  import ChevronRight from "@lucide/svelte/icons/chevron-right";
  import Repeat2 from "@lucide/svelte/icons/repeat-2";
  import NotebookPen from "@lucide/svelte/icons/notebook-pen";
  import Link2 from "@lucide/svelte/icons/link-2";
</script>

<!-- Define the decorative artwork once instead of hydrating a component
     and reactive paths for every occurrence in the practice lists. -->
<svg aria-hidden="true" width="0" height="0" style="position:absolute">
  <defs>
    <g id="row-code"><CodeXml /></g>
    <g id="row-design"><Network /></g>
    <g id="row-next"><ChevronRight strokeWidth={1.65} /></g>
    <g id="row-repeat"><Repeat2 /></g>
    <g id="row-note"><NotebookPen /></g>
    <g id="row-shared"><Link2 /></g>
  </defs>
</svg>
