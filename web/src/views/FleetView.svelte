<script lang="ts">
  import { SvelteFlowProvider } from '@xyflow/svelte'
  import AtelierDock from '../components/AtelierDock.svelte'
  import LayoutWizard from '../components/LayoutWizard.svelte'
  import FleetGraph from '../components/fleet/FleetGraph.svelte'
  import ModelGate from '../components/ModelGate.svelte'
  import { fleet } from '../lib/fleet.svelte'

  let { active }: { active: boolean } = $props()
</script>

<div class="fleet-shell">
  <AtelierDock />
  <div class="wizard-slot"><LayoutWizard /></div>
  <div class="graph">
    <ModelGate>
      {#if fleet.model}
        <div class="flow-host">
          <SvelteFlowProvider>
            <FleetGraph model={fleet.model} {active} />
          </SvelteFlowProvider>
        </div>
      {/if}
    </ModelGate>
  </div>
</div>

<style>
  .fleet-shell {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  .wizard-slot:not(:empty) {
    flex: none;
    padding: calc(var(--lh) / 2) 1ch 0;
  }
  .graph {
    position: relative;
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }
  /* ModelGate renders empty states or children; give the graph a real box to fill. */
  .graph :global(.empty-state) {
    flex: 1;
  }
  .flow-host {
    flex: 1;
    width: 100%;
    min-height: 0;
    height: 100%;
  }
  .flow-host :global(.fleet-flow),
  .flow-host :global(.svelte-flow) {
    width: 100%;
    height: 100%;
    min-height: 20rem;
  }
</style>
