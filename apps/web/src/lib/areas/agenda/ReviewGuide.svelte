<script lang="ts">
  import { reviewDays } from "./intervals";
  import Repeat2 from "@lucide/svelte/icons/repeat-2";
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
</script>

<details class="panel">
  <summary
    ><Repeat2 size={17} color="var(--blue)" />How reviews work <ChevronDown
      size={17}
    /></summary
  >
  <p>
    Try to recall the solution before opening your notes. After your first
    solve, come back in three days.
  </p>
  <h3>Days between reviews</h3>
  <ol aria-label="Review intervals in days">
    {#each reviewDays as days}
      <li>{days}</li>
    {/each}
  </ol>
  <p>
    Count from the day you actually review. After four unaided recalls, reviews
    pause until you restart.
  </p>
  <dl>
    <div>
      <dt>Again</dt>
      <dd>Tomorrow · Reset to step 1</dd>
    </div>
    <div>
      <dt>With help</dt>
      <dd>3 days · Same step</dd>
    </div>
    <div>
      <dt>Unaided</dt>
      <dd>Advance to the next step</dd>
    </div>
  </dl>
</details>

<style>
  details.panel {
    padding: 8px 22px;
  }
  summary {
    display: flex;
    align-items: center;
    gap: 9px;
    cursor: pointer;
    min-height: 44px;
    color: var(--ink);
    font-weight: 620;
    font-size: 0.96rem;
  }
  summary::-webkit-details-marker {
    display: none;
  }
  summary :global(svg:last-child) {
    margin-left: auto;
  }
  details[open] summary :global(svg:last-child) {
    transform: rotate(180deg);
  }
  details[open] {
    padding-bottom: 20px;
  }
  ol {
    max-width: 360px;
  }
  details {
    color: var(--muted);
    font-size: 0.91rem;
  }
  details p {
    margin-top: 12px;
    line-height: 1.6;
  }
  details h3 {
    color: var(--ink);
    font-size: 0.92rem;
    margin-top: 20px;
  }
  ol {
    padding: 0;
    margin: 12px 0 18px;
    display: flex;
    justify-content: space-between;
    list-style: none;
    background: linear-gradient(#becdf4, #becdf4) center/100% 2px no-repeat;
  }
  li {
    display: grid;
    place-items: center;
    width: 38px;
    aspect-ratio: 1;
    border-radius: 50%;
    border: 1px solid #c9d6fc;
    background: var(--pale);
    color: var(--blue);
    font-weight: 650;
  }
  dl {
    border-top: 1px solid var(--line);
    padding-top: 15px;
    margin-top: 18px;
    display: grid;
    gap: 9px;
  }
  dl div {
    display: flex;
    justify-content: space-between;
  }
  dt {
    color: var(--ink);
    font-weight: 600;
  }
</style>
