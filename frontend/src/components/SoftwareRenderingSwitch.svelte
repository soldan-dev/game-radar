<script lang="ts">
  import { onMount } from "svelte";
  import {
    GetSoftwareRendering,
    IsRestartRequired,
    RestartApp,
    SetSoftwareRendering,
  } from "wailsjs/go/app/App";
  import Button from "$lib/components/ui/button/button.svelte";
  import Switch from "$lib/components/ui/switch/switch.svelte";
  import RotateCw from "@lucide/svelte/icons/rotate-cw";
  import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
  import { t } from "$lib/i18n";
  import { safeLogError } from "../utils/logger";
  import ThemeParamHint from "./ThemeParamHint.svelte";

  let enabled = $state(true);
  let busy = $state(true);
  let restartRequired = $state(false);
  let restarting = $state(false);
  let error = $state("");

  function showError(message: string, err: unknown) {
    error = err instanceof Error ? err.message : String(err);
    safeLogError(message, err);
  }

  async function save(value: boolean) {
    busy = true;
    error = "";
    try {
      await SetSoftwareRendering(value);
      restartRequired = await IsRestartRequired();
    } catch (err) {
      enabled = !value;
      showError("Failed to save software rendering", err);
    } finally {
      busy = false;
    }
  }

  async function restart() {
    restarting = true;
    error = "";
    try {
      await RestartApp();
    } catch (err) {
      restarting = false;
      showError("Failed to restart the app", err);
    }
  }

  onMount(async () => {
    try {
      enabled = await GetSoftwareRendering();
      restartRequired = await IsRestartRequired();
      busy = false;
    } catch (err) {
      showError("Failed to load software rendering", err);
    }
  });
</script>

<div class="rounded-lg border bg-muted/20 p-3 space-y-3">
  <div class="flex items-center gap-2">
    <Switch
      id="softwareRendering"
      bind:checked={enabled}
      disabled={busy || restarting}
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
  {#if restartRequired}
    <div
      role="alert"
      class="flex flex-wrap items-center gap-3 rounded-md border border-amber-500/50 bg-amber-500/10 p-3"
    >
      <TriangleAlert class="size-5 shrink-0 text-amber-600" />
      <div class="min-w-0 flex-1 basis-48 text-sm">
        <p class="font-medium">{$t.restartRequired}</p>
        <p class="text-xs text-muted-foreground">{$t.restartRequiredDetails}</p>
      </div>
      <Button size="sm" onclick={restart} disabled={busy || restarting}>
        <RotateCw class="h-4 w-4" />
        <span>{$t.restartApp}</span>
      </Button>
    </div>
  {/if}
  {#if error}
    <p class="text-xs text-destructive">{error}</p>
  {/if}
</div>
