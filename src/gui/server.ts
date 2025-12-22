import { serve } from "std/http/server.ts";
import { llmManager } from "../llms/manager.ts";
import { loadConfig } from "../config/index.ts";
import { ObsidianVault } from "../obsidian/vault.ts";

const ALLOWED = ["ask", "plan", "agent", "second_brain"] as const;
type Mode = typeof ALLOWED[number];

let selectedMode: Mode = "ask";
let selectedProvider = "lmstudio";
let selectedModel = "";
let description = "";

function response(body: string, status = 200, contentType = "text/html") {
  return new Response(body, {
    status,
    headers: { "content-type": contentType },
  });
}

async function readFile(path: string) {
  try {
    const data = await Deno.readTextFile(path);
    return response(data, 200, path.endsWith(".css") ? "text/css" : path.endsWith(".js") ? "application/javascript" : "text/html");
  } catch (_) {
    return response("Not found", 404, "text/plain");
  }
}

export async function startGuiServer(port: number) {
  const root = new URL("../../", import.meta.url).pathname;
  const publicDir = root + "src/gui/public/";
  const logoPath = root + "docu/logo1.png";
  // Initialize defaults from config if available
  try {
    const cfg = await loadConfig();
    if (cfg.defaultProvider) selectedProvider = cfg.defaultProvider;
    if (cfg.defaultModel) selectedModel = cfg.defaultModel;
  } catch (_) {
    // ignore config load errors
  }
  console.log(`Atlas GUI server listening on http://localhost:${port}`);
  await serve(async (req) => {
    const url = new URL(req.url);
    const pathname = url.pathname;

    if (req.method === "GET" && (pathname === "/" || pathname === "/index.html")) {
      return await readFile(publicDir + "index.html");
    }

    if (req.method === "GET" && pathname === "/style.css") {
      return await readFile(publicDir + "style.css");
    }

    if (req.method === "GET" && pathname === "/app.js") {
      return await readFile(publicDir + "app.js");
    }

    if (req.method === "GET" && pathname === "/logo") {
      try {
        const data = await Deno.readFile(logoPath);
        return new Response(data, { status: 200, headers: { "content-type": "image/png" } });
      } catch (_) {
        return response("", 404, "text/plain");
      }
    }

    if (req.method === "GET" && pathname === "/api/state") {
      return response(
        JSON.stringify({ mode: selectedMode, provider: selectedProvider, model: selectedModel, description }),
        200,
        "application/json",
      );
    }

    if (req.method === "POST" && pathname === "/api/select") {
      try {
        const body = await req.json();
        const mode = body?.mode as Mode;
        if (!ALLOWED.includes(mode)) {
          return response(JSON.stringify({ ok: false, error: "invalid_mode" }), 400, "application/json");
        }
        selectedMode = mode;
        return response(JSON.stringify({ ok: true, mode: selectedMode }), 200, "application/json");
      } catch (_) {
        return response(JSON.stringify({ ok: false, error: "bad_request" }), 400, "application/json");
      }
    }

    if (req.method === "GET" && pathname === "/api/providers") {
      const providers = await llmManager.getAvailableProviders();
      return response(
        JSON.stringify({ providers, selectedProvider, selectedModel }),
        200,
        "application/json",
      );
    }

    if (req.method === "POST" && pathname === "/api/config") {
      try {
        const body = await req.json();
        const prov = String(body?.provider || "");
        const model = String(body?.model || "");
        const providers = await llmManager.getAvailableProviders();
        if (!providers.includes(prov)) {
          return response(JSON.stringify({ ok: false, error: "invalid_provider" }), 400, "application/json");
        }
        selectedProvider = prov;
        selectedModel = model;
        return response(JSON.stringify({ ok: true, provider: selectedProvider, model: selectedModel }), 200, "application/json");
      } catch (_) {
        return response(JSON.stringify({ ok: false, error: "bad_request" }), 400, "application/json");
      }
    }

    if (req.method === "POST" && pathname === "/api/describe") {
      try {
        const body = await req.json();
        description = String(body?.description || "");
        return response(JSON.stringify({ ok: true }), 200, "application/json");
      } catch (_) {
        return response(JSON.stringify({ ok: false, error: "bad_request" }), 400, "application/json");
      }
    }

    if (req.method === "POST" && pathname === "/api/execute") {
      try {
        const body = await req.json().catch(() => ({}));
        const mode = (body?.mode as Mode) || selectedMode;
        const prov = String(body?.provider || selectedProvider);
        const model = String(body?.model || selectedModel);
        const desc = String(body?.description || description);

        const cfg = await loadConfig();
        const llmCfg: any = { provider: prov, model };
        if (prov === "lmstudio") llmCfg.apiUrl = cfg.lmstudio.url;
        else if (prov === "ollama") llmCfg.apiUrl = cfg.ollama.url;
        else if (prov === "openai") {
          llmCfg.apiUrl = cfg.openai.url;
          llmCfg.apiKey = cfg.openai.apiKey || Deno.env.get("OPENAI_API_KEY");
        } else if (prov === "mammoth") {
          llmCfg.apiUrl = cfg.mammoth.url;
          llmCfg.apiKey = cfg.mammoth.apiKey || Deno.env.get("MAMMOTH_API_KEY");
        }

        let prompt = desc;
        if (mode === "plan") {
          prompt = `You are an expert project manager. Create a detailed project plan for:\n\nProject: "${desc}"\n\nReturn a structured plan with phases, tasks, estimates, and priorities.`;
        } else if (mode === "agent") {
          prompt = `Break down this goal into actionable steps and provide a concise execution summary:\n\nGoal: "${desc}"\n\nInclude: tasks, reasoning, and next steps.`;
        } else if (mode === "second_brain") {
          if (!cfg.obsidianVaultPath) {
            return response(JSON.stringify({ ok: false, error: "no_vault" }), 400, "application/json");
          }
          const vault = new ObsidianVault(cfg.obsidianVaultPath);
          const results = await vault.queryVault(desc);
          const relevant = results.slice(0, 3);
          const context = relevant.length
            ? `Based on these notes from your vault:\n\n${relevant.map((n, i) => `Note ${i + 1}:\n${n.slice(0, 500)}...`).join("\n\n---\n\n")}\n\n`
            : "No relevant notes found in vault. ";
          prompt = `${context}Please provide a comprehensive answer to: "${desc}"`;
        }

        const resp = await llmManager.chat([{ role: "user", content: prompt }], llmCfg);
        return response(
          JSON.stringify({ ok: true, content: resp.content, model: resp.model, duration: resp.duration }),
          200,
          "application/json",
        );
      } catch (e) {
        const msg = e instanceof Error ? e.message : String(e);
        return response(JSON.stringify({ ok: false, error: msg }), 500, "application/json");
      }
    }

    return response("Not found", 404, "text/plain");
  }, { port, hostname: "0.0.0.0" });
}
