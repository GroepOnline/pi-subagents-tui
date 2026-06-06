#!/usr/bin/env node

/**
 * simulate-orchestrator.mjs
 *
 * Simulates the pi-agent-orchestrator spawning the cinematic-tui sidecar.
 * Sends periodic JSON payloads (matching the orchestrator's CinematicPayload format)
 * to the sidecar's stdin, captures the ANSI output, and displays the rendered text.
 *
 * Usage:
 *   node scripts/simulate-orchestrator.mjs
 *   node scripts/simulate-orchestrator.mjs --path ./cinematic-tui
 *   node scripts/simulate-orchestrator.mjs --payload test/payloads/dashboard.json
 *   node scripts/simulate-orchestrator.mjs --raw
 */

import { spawn } from "node:child_process";
import { readFileSync, existsSync } from "node:fs";
import { resolve, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const ROOT = resolve(__dirname, "..");

// --- ANSI stripping ---

// Matches common ANSI escape sequences:
//   \x1b[X    - CSI sequences like \x1b[H, \x1b[2J, \x1b[38;2;R;G;Bm
//   \x1b]X    - OSC sequences like \x1b]0;title\x07
//   \x1b(X    - Alternate charset like \x1b(B
//   \x1b#X    - Line attribute like \x1b#8
//   \x1b%X    - charset selection
//   \x1b (NUL char) - some legacy
//   ECMA-48 control chars: \x07 (BEL), \x08 (BS), \x0E (SO), \x0F (SI)
const ANSI_PATTERN =
  // eslint-disable-next-line no-control-regex
  /[\x1b\x9b\x9d\x98\x9f][[\]#()];?[\x20-\x3f]*[\x21-\x2f]*[\x40-\x7e]+|[\x1b\x9b\x9d\x98\x9f](?:\(B|\)-|[0-9]+(?:\;[0-9]+)*m|.[\x30-\x3f]*[\x20-\x2f]*[\x40-\x7e])|[\x07\x08\x0e\x0f]/g;

/**
 * Strip ANSI escape codes from a string, keeping only visible text.
 * Also removes carriage returns and trailing whitespace per line.
 */
function stripAnsi(str) {
  return str
    .replace(ANSI_PATTERN, "")
    .replace(/\r\n/g, "\n")   // normalize CRLF
    .replace(/\r/g, "\n");    // normalize bare CR
}

/**
 * Extract the last complete rendered frame from the raw ANSI buffer.
 * Bubble Tea writes full frames sequentially, each preceded by a cursor-home
 * sequence (\x1b[H).  We split on these boundaries and return the last one.
 */
function extractLastFrame(raw) {
  // Split on cursor-home sequences that mark the start of a new frame
  const frames = raw.split(/\x1b\[H/).filter(Boolean);
  if (frames.length === 0) return stripAnsi(raw);
  const lastRaw = frames[frames.length - 1];
  return stripAnsi(lastRaw);
}

/**
 * Format stripped output nicely: trim leading/trailing blank lines,
 * remove trailing whitespace, and show a clean box.
 */
function formatStripped(text) {
  const lines = text.split("\n");
  // Trim empty lines from start and end
  let start = 0;
  while (start < lines.length && lines[start].trim() === "") start++;
  let end = lines.length;
  while (end > start && lines[end - 1].trim() === "") end--;
  const cleaned = lines.slice(start, end).map((l) => l.trimEnd());
  return cleaned.join("\n");
}

// --- Args ---
const args = process.argv.slice(2);
const getArg = (flag) => {
  const idx = args.indexOf(flag);
  if (idx !== -1 && idx + 1 < args.length) return args[idx + 1];
  return null;
};

const binaryPath = getArg("--path") || resolve(ROOT, "cinematic-tui");
const initialPayloadFile = getArg("--payload");
const tickIntervalMs = parseInt(getArg("--interval") || "2000", 10);
const maxTicks = parseInt(getArg("--ticks") || "5", 10);
const showRaw = args.includes("--raw");

// --- Payload scenarios ---
function buildDashboardScenario() {
  return {
    agents: [
      {
        id: "planner-1",
        type: "Plan",
        name: "Planner",
        description: "Strategic planning agent",
        status: "running",
        tokens: 1240 + Math.floor(Math.random() * 100),
        turns: 3,
        maxTurns: 8,
        progress: 35,
        activity: "Reviewing implementation plan...",
        spinner: "\u280b",
        duration: "12.3s",
        durationMs: 12300,
        toolUses: 7,
        modelName: "claude-sonnet-4-20250514",
        tags: ["thinking"],
      },
      {
        id: "builder-2",
        type: "Explore",
        name: "Builder",
        description: "Code exploration and modification agent",
        status: "running",
        tokens: 3890 + Math.floor(Math.random() * 200),
        turns: 5,
        maxTurns: 12,
        progress: 72,
        activity: "Applying widget lifecycle fixes",
        spinner: "\u2819",
        duration: "45.2s",
        durationMs: 45200,
        toolUses: 14,
        modelName: "claude-sonnet-4-20250514",
        tags: ["isolated"],
        groupId: "main-group",
      },
      {
        id: "verifier-3",
        type: "Analysis",
        name: "Verifier",
        description: "Validates and verifies output",
        status: "completed",
        tokens: 512,
        turns: 2,
        maxTurns: 5,
        progress: 100,
        activity: "All checks passed",
        spinner: "",
        duration: "3.2s",
        durationMs: 3200,
        toolUses: 3,
        modelName: "claude-sonnet-4-20250514",
        groupId: "main-group",
      },
    ],
    showActivityStream: true,
    showTokenUsage: true,
    showTurnProgress: true,
  };
}

function buildMixedScenario() {
  return {
    agents: [
      {
        id: "scout-a",
        type: "Explore",
        name: "Scout",
        description: "Explores the codebase",
        status: "running",
        tokens: 890 + Math.floor(Math.random() * 50),
        turns: 2,
        maxTurns: 10,
        progress: 18,
        activity: "Mapping codebase...",
        spinner: "\u280b",
        duration: "8.1s",
        durationMs: 8100,
        toolUses: 3,
        modelName: "claude-sonnet-4-20250514",
      },
      {
        id: "fixer-b",
        type: "general-purpose",
        name: "Fixer",
        description: "Debugging and fixing agent",
        status: "error",
        tokens: 2100,
        turns: 4,
        maxTurns: 8,
        progress: 64,
        activity: "Attempted fix",
        error: "Build failed: lint errors in 3 files",
        modelName: "claude-sonnet-4-20250514",
      },
      {
        id: "ship-c",
        type: "Plan",
        name: "Release",
        description: "Release preparation agent",
        status: "steered",
        tokens: 340,
        turns: 1,
        maxTurns: 5,
        progress: 100,
        activity: "Steered to wrap up",
        tags: ["isolated"],
        modelName: "claude-sonnet-4-20250514",
      },
      {
        id: "queue-d",
        type: "Analysis",
        name: "Analyzer",
        status: "queued",
        modelName: "claude-sonnet-4-20250514",
      },
    ],
    showActivityStream: true,
    showTokenUsage: true,
    showTurnProgress: true,
  };
}

function buildIdleScenario() {
  return {
    agents: [],
    showActivityStream: true,
    showTokenUsage: true,
    showTurnProgress: true,
  };
}

const scenarios = [buildDashboardScenario, buildMixedScenario, buildIdleScenario];

// --- Main ---
async function main() {
  if (!existsSync(binaryPath)) {
    console.error(`Sidecar binary not found at: ${binaryPath}`);
    console.error(`   Build it first: go build -o cinematic-tui .`);
    process.exit(1);
  }

  console.log(`Spawning sidecar: ${binaryPath}`);
  console.log(`   Interval: ${tickIntervalMs}ms, Max ticks: ${maxTicks}\n`);

  const sidecar = spawn(binaryPath, ["--sidecar"], {
    stdio: ["pipe", "pipe", "pipe"],
  });

  // Collect stderr (sidecar logs)
  sidecar.stderr.on("data", (chunk) => {
    const lines = chunk.toString().trim().split("\n");
    for (const line of lines) {
      if (line.includes("[sidecar]")) {
        console.log(`  [sidecar] ${line.replace("[sidecar]", "").trim()}`);
      }
    }
  });

  // Collect stdout (ANSI-rendered TUI)
  let stdoutBuffer = "";
  sidecar.stdout.on("data", (chunk) => {
    stdoutBuffer += chunk.toString();
  });

  // Handle sidecar exit
  sidecar.on("exit", (code) => {
    console.log(`\nSidecar exited with code ${code}`);

    if (stdoutBuffer) {
      if (showRaw) {
        console.log("\n--- Captured stdout (raw) ---");
        console.log(stdoutBuffer);
        console.log("--- End ---\n");
      } else {
        const lastFrame = extractLastFrame(stdoutBuffer);
        const formatted = formatStripped(lastFrame);
        if (formatted) {
          console.log("\n--- Rendered TUI (last frame) ---");
          console.log(formatted);
          console.log("--- End ---\n");
        }
        // Show frame stats
        const frameCount = stdoutBuffer.split(/\x1b\[H/).length;
        const strippedLen = stripAnsi(stdoutBuffer).length;
        console.log(`   Frames captured: ${frameCount}`);
        console.log(`   Raw bytes: ${stdoutBuffer.length}`);
        console.log(`   Text chars: ${strippedLen}`);
      }
    }
  });

  sidecar.on("error", (err) => {
    console.error(`Failed to spawn sidecar: ${err.message}`);
    process.exit(1);
  });

  // Give the sidecar a moment to start
  await sleep(500);

  // Determine total timeout
  let exitTimeout;

  // If a payload file was given, send it once and wait briefly
  if (initialPayloadFile) {
    const filePath = resolve(ROOT, initialPayloadFile);
    if (!existsSync(filePath)) {
      console.error(`Payload file not found: ${filePath}`);
      sidecar.kill();
      process.exit(1);
    }
    const payload = readFileSync(filePath, "utf-8");
    console.log(`Sending payload from file: ${initialPayloadFile}`);
    console.log(`   Payload size: ${payload.length} bytes\n`);
    sidecar.stdin.write(payload + "\n");
    exitTimeout = 5000;
  } else {
    // Cycle through scenarios
    exitTimeout = (maxTicks + 2) * tickIntervalMs + 5000;
    let tick = 0;
    let scenarioIdx = 0;
    const interval = setInterval(() => {
      tick++;
      if (tick > maxTicks) {
        clearInterval(interval);
        console.log("\nAll ticks sent. Waiting for output...");
        setTimeout(() => {
          sidecar.stdin.end();
          setTimeout(() => {
            if (!sidecar.killed) {
              sidecar.kill("SIGTERM");
            }
          }, 1500);
        }, 2000);
        return;
      }

      const scenarioFn = scenarios[scenarioIdx % scenarios.length];
      scenarioIdx++;
      const payload = scenarioFn();
      const json = JSON.stringify(payload, null, 2);

      console.log(`[Tick ${tick}/${maxTicks}] Sending ${payload.agents.length} agents`);
      console.log(`   Statuses: ${payload.agents.map((a) => a.status).join(", ")}`);
      console.log(`   Payload: ${json.length} bytes\n`);

      sidecar.stdin.write(json + "\n");
    }, tickIntervalMs);
  }

  // Wait for completion
  await new Promise((resolvePromise) => {
    sidecar.on("exit", resolvePromise);
    setTimeout(() => {
      if (!sidecar.killed) {
        console.log("\nTimeout reached, killing sidecar...");
        sidecar.kill("SIGTERM");
      }
      resolvePromise();
    }, exitTimeout);
  });

  console.log("\nSimulation complete.");
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

main().catch((err) => {
  console.error("Fatal error:", err);
  process.exit(1);
});
