import { startGuiServer } from "./server.ts";

export async function guiCommand(opts: { port: number }) {
  const url = `http://localhost:${opts.port}`;
  console.log("Starting Atlas GUI...");
  await startGuiServer(opts.port);
  console.log(`GUI available at ${url}`);
  // Try to open default browser; if permission denied, just print URL
  try {
    const os = Deno.build.os;
    if (os === "darwin") {
      const c = new Deno.Command("open", { args: [url] });
      await c.output().catch(() => {});
    } else if (os === "linux") {
      const c = new Deno.Command("xdg-open", { args: [url] });
      await c.output().catch(() => {});
    } else if (os === "windows") {
      const c = new Deno.Command("cmd", { args: ["/c", "start", url] });
      await c.output().catch(() => {});
    }
  } catch (_) {
    // ignore permission errors
  }
}
