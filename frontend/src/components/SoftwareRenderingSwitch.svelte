<script lang="ts">
  import { onMount } from "svelte";
  import {
    GetSoftwareRendering,
    SetSoftwareRendering,
  } from "wailsjs/go/app/App";
  import Switch from "$lib/components/ui/switch/switch.svelte";
  import { t } from "$lib/i18n";
  import { safeLogError } from "../utils/logger";
  import ThemeParamHint from "./ThemeParamHint.svelte";

  let enabled = $state(true);
  let busy = $state(true);
  let error = $state("");

  async function save(value: boolean) {
    busy = true;
    error = "";
    try {
      await SetSoftwareRendering(value);
    } catch (err) {
      enabled = !value;
      error = err instanceof Error ? err.message : String(err);
      safeLogError("Failed to save software rendering", err);
    } finally {
      busy = false;
    }
  }

  onMount(async () => {
    try {
      enabled = await GetSoftwareRendering();
      busy = false;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
      safeLogError("Failed to load software rendering", err);
    }
  });
</script>

<div class="rounded-lg border bg-muted/20 p-3 space-y-1">
  <div class="flex items-center gap-2">
    <Switch
      id="softwareRendering"
      bind:checked={enabled}
      disabled={busy}
      onCheckedChange={save}
    />
    <label for="softwareRendering" class="cursor-pointer text-sm">
      {$t.softwareRendering}
    </label>
    <ThemeParamHint
      description={$t.softwareRenderingHint}
      ariaLabel={$t.themeParamTooltipAria}
    />
  </div>
  <p class="text-xs text-muted-foreground">{$t.softwareRenderingRestart}</p>
  {#if error}
    <p class="text-xs text-destructive">{error}</p>
  {/if}
</div>
