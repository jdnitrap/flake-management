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
        <SvelteFlowProvider>
          <FleetGraph model={fleet.model} {active} />
        </SvelteFlowProvider>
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
    padding: calc(var(--lh) / 2) 1ch 0;
  }
  .graph {
    flex: 1;
    min-height: 0;
  }
</style>
