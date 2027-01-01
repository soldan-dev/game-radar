<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { EventsOn } from "wailsjs/runtime/runtime";
  import { GetTheme, ReportRadarStats } from "wailsjs/go/app/App";
  import { models } from "wailsjs/go/models";

  import {
    createRadarState,
    resetRadarState,
    drawRadar,
    addBlip,
    createRadarStats,
    isRadarActive,
    type RadarState,
  } from "./lib/radarCanvas";
  import { colorToRgbaWithOpacity } from "./utils/color";

  interface Props {
    overlay?: boolean;
  }

  const { overlay = false }: Props = $props();

  let canvas: HTMLCanvasElement;
  let ctx: CanvasRenderingContext2D | null = null;
  let animationFrame = 0;
  let radarState: RadarState = createRadarState();

  let destroyed = false;
  let unsubscribe: (() => void) | undefined;
  let lastView = "";

  const STATS_INTERVAL_MS = 10_000;
  let statsStart = performance.now();
  let lastFrame = 0;
  let frames = 0;
  let maxFrameGap = 0;

  function reportStats(time: number) {
    frames += 1;
    if (lastFrame) maxFrameGap = Math.max(maxFrameGap, time - lastFrame);
    lastFrame = time;

    const elapsed = time - statsStart;
    if (elapsed < STATS_INTERVAL_MS) return;

    const stats = radarState.stats;
    if (overlay && stats.blips > 0) {
      ReportRadarStats(
        Math.round((frames * 1000) / elapsed),
        Math.round(maxFrameGap),
        stats.blips,
        stats.dropped,
        stats.latencyCount ? Math.round(stats.latencySum / stats.latencyCount) : 0,
        Math.round(stats.latencyMax),
      ).catch(() => {});
    }
    radarState.stats = createRadarStats();
    statsStart = time;
    frames = 0;
    maxFrameGap = 0;
  }

  function loop(time: number) {
    if (ctx && canvas) {
      // Redraw only while something is fading or the window changed: an idle radar costs no GPU time.
      const view = `${window.innerWidth}x${window.innerHeight}@${window.devicePixelRatio}`;
      if (view !== lastView || isRadarActive(radarState)) {
        lastView = view;
        drawRadar(ctx, canvas, radarState, { fitToContainer: overlay });
      }
    }
    reportStats(time);
    animationFrame = requestAnimationFrame(loop);
  }

  onMount(async () => {
    ctx = canvas.getContext("2d");
    const theme = await GetTheme();
    if (destroyed) return;
    resetRadarState(radarState, theme);
    animationFrame = requestAnimationFrame(loop);

    unsubscribe = EventsOn("radar-data", (data: models.Blip) => {
      addBlip(radarState, data);
    });
  });

  onDestroy(() => {
    destroyed = true;
    unsubscribe?.();
    cancelAnimationFrame(animationFrame);
    radarState.blips = [];
    if (ctx) {
      ctx.clearRect(0, 0, canvas.width, canvas.height);
    }
    if (canvas) {
      canvas.width = 0;
      canvas.height = 0;
    }
  });
</script>

<div class="radar-container" class:overlay>
  <canvas
    bind:this={canvas}
    style={overlay
      ? undefined
      : `box-shadow: inset 0 0 24px ${colorToRgbaWithOpacity(radarState.theme?.radar_color, 0.2)};`}
  ></canvas>
</div>

<style>
  .radar-container {
    display: inline-block;
  }

  .radar-container.overlay {
    display: flex;
    width: 100%;
    height: 100%;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }

  canvas {
    display: block;
    border-radius: 9999px;
  }

  .overlay canvas {
    flex-shrink: 0;
  }
</style>
