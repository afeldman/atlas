# Project Documentation

Generated: 2025-12-22T13:37:35.650Z
Total Files Documented: 23

## Files

### ui/index.ts

**Exports:** showWelcome, showMenu, showProviders, showLoading, showSuccess, showError, showInfo, formatCode, showResponse

#### Functions

- **showWelcome()** — Function showWelcome
- **ascii(= `
┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
┃                                                  ┃
┃           ${bold(cyan("🧠  ATLAS CLI v2.0")** — Function ascii
- **showMenu()** — Function showMenu
- **showProviders(available: string[], current: string)** — Function showProviders
- **symbol(= provider === current ? green("✓")** — Function symbol
- **showLoading(message: string)** — Function showLoading
- **frames(= ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"];
  let currentFrame = 0;
  
  const interval = setInterval(()** — Function frames
- **showSuccess(message: string)** — Function showSuccess
- **showError(message: string)** — Function showError
- **showInfo(message: string)** — Function showInfo
- **formatCode(code: string, language = "typescript")** — Function formatCode
- **showResponse(response: string, model: string, duration?: number)** — Function showResponse

### dev.ts

#### Functions

- **main()** — Function main
- **config(= await loadConfig()** — Function config
- **available(= await llmManager.getAvailableProviders()** — Function available
- **command(= Deno.args[0];
  const args = Deno.args.slice(1)** — Function command
- **prompt(= args.join(" ")** — Function prompt
- **response(= await llmManager.chat(
        [{ role: "user", content: "Say hello in one word" }], { provider: "lmstudio", model: "deepseek-coder-33b-instruct" })** — Function response
- **message(= error instanceof Error ? error.message : String(error)** — Function message

### config/index.ts

**Exports:** AtlasConfig, loadConfig, saveConfig

#### Functions

- **DEFAULT_CONFIG(: AtlasConfig = {
  defaultProvider: "lmstudio", defaultModel: "deepseek-coder-33b-instruct", lmstudio: {
    url: "http://127.0.0.1:1234", }, ollama: {
    url: "http://localhost:11434", }, openai: {
    apiKey: "", url: "https://api.openai.com/v1", }, mammoth: {
    apiKey: "", url: "https://api.mammouth.ai/v1", }, mcp: {
    serverUrl: "http://localhost:8000", enabled: false, }, obsidianVaultPath: undefined, dbDir: ".atlas", temperature: 0.7, maxTokens: 2000, };

export async function loadConfig()** — Function DEFAULT_CONFIG
- **configHome(= Deno.env.get("ATLAS_CONFIG")** — Function configHome
- **configPath(= `${configHome}/config.yaml`;

  try {
    const content = await Deno.readTextFile(configPath)** — Function configPath
- **parsed(= parseYaml(content)** — Function parsed
- **saveConfig(config: AtlasConfig)** — Function saveConfig
- **configHome(= Deno.env.get("ATLAS_CONFIG")** — Function configHome
- **configPath(= `${configHome}/config.yaml`;
  const yaml = `defaultProvider: ${config.defaultProvider}
defaultModel: ${config.defaultModel}
lmstudio:
  url: ${config.lmstudio.url}
ollama:
  url: ${config.ollama.url}
obsidianVaultPath: ${config.obsidianVaultPath || ""}
dbDir: ${config.dbDir}
temperature: ${config.temperature}
maxTokens: ${config.maxTokens}
`;
  await Deno.writeTextFile(configPath, yaml)** — Function configPath

### tui/command.ts

**Exports:** tuiCommand

#### Functions

- **prompt(question: string, defaultValue = "")** — Function prompt
- **q(= defaultValue ? `${question} (${defaultValue})** — Function q
- **buf(= new Uint8Array(1024)** — Function buf
- **n(= await Deno.stdin.read(buf)** — Function n
- **input(= n ? new TextDecoder()** — Function input
- **asciiBanner()** — Function asciiBanner
- **art(= `
${cyan("      _        _           ")** — Function art
- **tuiCommand(cfg?: AtlasConfig)** — Function tuiCommand
- **config(= cfg || await loadConfig()** — Function config
- **available(= await llmManager.getAvailableProviders()** — Function available
- **provIndex(= parseInt(await prompt("Provider Nummer wählen", "1")** — Function provIndex
- **provider(= available[Math.max(0, Math.min(available.length - 1, provIndex - 1)** — Function provider
- **model(= await prompt("Modell eingeben", config.defaultModel || "")** — Function model
- **description(= await prompt("Beschreibung / Aufgabe")** — Function description
- **modes(= ["ask", "plan", "agent", "second_brain"] as const;
  modes.forEach((m, i)** — Function modes
- **modeIndex(= parseInt(await prompt("Modus Nummer wählen", "1")** — Function modeIndex
- **mode(= modes[Math.max(0, Math.min(modes.length - 1, modeIndex - 1)** — Function mode
- **mcpChoice(= await prompt("MCP-Tools nutzen? [1=Nein, 2=Lokal, 3=Docker]", "1")** — Function mcpChoice
- **msg(= e instanceof Error ? e.message : String(e)** — Function msg
- **again(= (await prompt("Nochmal ausführen? (y/N)** — Function again

### mcp/docker-client.ts

**Exports:** DockerMCPConfig, DockerMCPClient

#### Functions

- **response(= await fetch(this.serverUrl, {
        signal: AbortSignal.timeout(2000)** — Function response
- **response(= await fetch(`${this.serverUrl}/tools`)** — Function response
- **data(= await response.json()** — Function data
- **response(= await fetch(`${this.serverUrl}/execute`, {
        method: "POST", headers: {
          "Content-Type": "application/json", }, body: JSON.stringify({
          name: call.name, input: call.input, })** — Function response
- **error(= await response.text()** — Function error
- **result(= await response.json()** — Function result
- **messages(: ChatMessage[] = [];

    if (systemPrompt)** — Function messages
- **response(= await llmManager.chat(messages, llmConfig)** — Function response
- **assistantMessage(= response.content;
      messages.push({ role: "assistant", content: assistantMessage })** — Function assistantMessage
- **toolCalls(= this.parseToolCalls(assistantMessage)** — Function toolCalls
- **results(: string[] = [];
      for (const call of toolCalls)** — Function results
- **result(= await this.executeTool(call)** — Function result
- **toolResultsMessage(=
        `Tool execution results:\n\n${results.join("\n\n")** — Function toolResultsMessage
- **calls(: Array<{ name: string; input: Record<string, unknown> }> = [];

    // Try multiple parsing strategies

    // 1. JSON code blocks
    const codeBlockRegex = /```(?:json)** — Function calls
- **json(= JSON.parse(match[1])** — Function json
- **inlineJsonRegex(= /\{[\s\S]*?"(?:tool|name)** — Function inlineJsonRegex
- **matches(= text.matchAll(inlineJsonRegex)** — Function matches
- **json(= JSON.parse(m[0])** — Function json
- **readPattern(=
        /(?:read|open|check|view|examine)** — Function readPattern
- **path(= rm[1];
        calls.push({ name: "read_file", input: { path } })** — Function path
- **writePattern(=
        /(?:create|write|add|generate)** — Function writePattern
- **path(= wm[1];
        calls.push({
          name: "write_file", input: {
            path, content: `Auto-generated by agent: ${new Date()** — Function path
- **listPattern(=
        /(?:list|find|show|display)** — Function listPattern
- **path(= lm[1];
        calls.push({ name: "list_files", input: { path } })** — Function path

#### Classes

- **DockerMCPClient** — Class DockerMCPClient

### mcp/types.ts

**Exports:** Tool, ToolCall, ToolResult, ToolUseBlock, TextBlock, ContentBlock

### mcp/docs.ts

**Exports:** name, FileDocumentation, ProjectDocumentation, generateProjectDocumentation, formatProjectDocumentation, autoDocumentProject

#### Functions

- **readFileContent(path: string)** — Function readFileContent
- **extractJSDocComment(content: string, startLine: number)** — Function extractJSDocComment
- **lines(= content.split("\n")** — Function lines
- **line(= lines[i].trim()** — Function line
- **extractFunctions(content: string, fileName: string)** — Function extractFunctions
- **functions(: FileDocumentation["functions"] = [];

  // Match: function name(...)** — Function functions
- **funcRegex(=
    /(?:^|\n)** — Function funcRegex
- **name(= match[1];
    const params = match[2].split(", ")** — Function name
- **lineNum(= content.substring(0, match.index)** — Function lineNum
- **jsDoc(= extractJSDocComment(content, lineNum)** — Function jsDoc
- **description(= jsDoc ? extractDescription(jsDoc)** — Function description
- **extractClasses(content: string)** — Function extractClasses
- **classes(: FileDocumentation["classes"] = [];

  const classRegex = /(?:^|\n)** — Function classes
- **name(= match[1];
    const lineNum = content.substring(0, match.index)** — Function name
- **jsDoc(= extractJSDocComment(content, lineNum)** — Function jsDoc
- **description(= jsDoc ? extractDescription(jsDoc)** — Function description
- **extractExports(content: string)** — Function extractExports
- **exports(: string[] = [];

  // export { name }
  const namedExportsRegex = /export\s*\{\s*([^}]+)** — Function exports
- **names(= match[1].split(", ")** — Function names
- **directExportRegex(= /export\s+(?:const|function|class|interface|type|async\s+function)** — Function directExportRegex
- **extractDescription(jsDoc: string)** — Function extractDescription
- **lines(= jsDoc.split("\n")** — Function lines
- **cleaned(= line.replace(/^\s*\*+\s*/, "")** — Function cleaned
- **isCodeFile(path: string)** — Function isCodeFile
- **codeExts(= [".ts", ".js", ".tsx", ".jsx", ".py"];
  const ext = parse(path)** — Function codeExts
- **walkDirectory(dir: string, ignorePatterns: string[] = [
    "node_modules", "dist", "build", ".git", "target", "__pycache__", ], )** — Function walkDirectory
- **files(: string[] = [];

  try {
    for await (const entry of Deno.readDir(dir)** — Function files
- **fullPath(= `${dir}/${entry.name}`;

      // Check ignore patterns
      if (ignorePatterns.some((p)** — Function fullPath
- **subFiles(= await walkDirectory(fullPath, ignorePatterns)** — Function subFiles
- **generateProjectDocumentation(projectRoot: string, )** — Function generateProjectDocumentation
- **files(: FileDocumentation[] = [];
  const sourceFiles = await walkDirectory(projectRoot)** — Function files
- **content(= await readFileContent(filePath)** — Function content
- **relativePath(= filePath.replace(projectRoot + "/", "")** — Function relativePath
- **formatProjectDocumentation(docs: ProjectDocumentation, )** — Function formatProjectDocumentation
- **autoDocumentProject(projectRoot: string)** — Function autoDocumentProject
- **docs(= await generateProjectDocumentation(projectRoot)** — Function docs

### mcp/client.ts

**Exports:** MCPClient

#### Functions

- **tools(= this.getTools()** — Function tools
- **toolDescriptions(= tools
      .map(
        (t)** — Function toolDescriptions
- **systemWithTools(=
      `${systemPrompt || "You are a helpful assistant."}\n\nYou have access to these tools:\n\n${toolDescriptions}\n\nWhen you need to use a tool, format your response as JSON in a code block like:\n\`\`\`json\n{"tool": "tool_name", "input": {...}}\n\`\`\`\n\nYou can use multiple tools in one response.`;

    const messages: ChatMessage[] = [
      { role: "user", content: initialPrompt }, ];

    let iteration = 0;
    while (iteration < this.maxIterations)** — Function systemWithTools
- **response(= await llmManager.chat(messages, config)** — Function response
- **assistantMessage(= response.content;
      messages.push({ role: "assistant", content: assistantMessage })** — Function assistantMessage
- **toolCalls(= this.parseToolCalls(assistantMessage)** — Function toolCalls
- **results(: string[] = [];
      for (const call of toolCalls)** — Function results
- **result(= await this.server.executeTool(call)** — Function result
- **toolResultsMessage(= `Tool execution results:\n\n${results.join("\n\n")** — Function toolResultsMessage
- **calls(: Array<{ name: string; input: Record<string, unknown> }> = [];

    // Try multiple parsing strategies
    
    // 1. JSON code blocks
    const codeBlockRegex = /```(?:json)** — Function calls
- **json(= JSON.parse(match[1])** — Function json
- **inlineJsonRegex(= /\{[\s\S]*?"(?:tool|name)** — Function inlineJsonRegex
- **matches(= text.matchAll(inlineJsonRegex)** — Function matches
- **json(= JSON.parse(m[0])** — Function json
- **readPattern(= /(?:read|open|check|view|examine)** — Function readPattern
- **path(= rm[1];
        calls.push({ name: "read_file", input: { path } })** — Function path
- **writePattern(= /(?:create|write|add|generate)** — Function writePattern
- **path(= wm[1];
        calls.push({
          name: "write_file", input: { path, content: `Auto-generated by agent: ${new Date()** — Function path
- **listPattern(= /(?:list|find|show|display)** — Function listPattern
- **path(= lm[1];
        calls.push({ name: "list_files", input: { path } })** — Function path

#### Classes

- **MCPClient** — Class MCPClient

### mcp/server.ts

**Exports:** MCPServer

#### Functions

- **tool(= this.tools.get(call.name)** — Function tool
- **msg(= error instanceof Error ? error.message : String(error)** — Function msg
- **fullPath(= this.resolvePath(input.path)** — Function fullPath
- **content(= await Deno.readTextFile(fullPath)** — Function content
- **fullPath(= this.resolvePath(input.path)** — Function fullPath
- **dir(= fullPath.substring(0, fullPath.lastIndexOf("/")** — Function dir
- **dir(= input.path ? this.resolvePath(input.path)** — Function dir
- **entries(= await Deno.readDir(dir)** — Function entries
- **files(: string[] = [];
      for await (const entry of entries)** — Function files
- **cmd(= input.command.split(" ")** — Function cmd
- **process(= new Deno.Command(cmd[0], {
        args: cmd.slice(1)** — Function process
- **result(= await process.output()** — Function result
- **stdout(= new TextDecoder()** — Function stdout
- **stderr(= new TextDecoder()** — Function stderr
- **output(= stdout + (stderr ? `\nStderr: ${stderr}` : "")** — Function output

#### Classes

- **MCPServer** — Class MCPServer

### gui/public/app.js

#### Functions

- **ALLOWED(= ["ask", "plan", "agent", "second_brain"];

function setActive(mode)** — Function ALLOWED
- **activeEl(= document.getElementById("active")** — Function activeEl
- **loadState()** — Function loadState
- **state(= await stateRes.json()** — Function state
- **prov(= await provRes.json()** — Function prov
- **providerSelect(= document.getElementById("provider")** — Function providerSelect
- **opt(= document.createElement("option")** — Function opt
- **selectMode(mode)** — Function selectMode
- **res(= await fetch("/api/select", {
      method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ mode })** — Function res
- **data(= await res.json()** — Function data
- **provider(= document.getElementById("provider")** — Function provider
- **model(= document.getElementById("model")** — Function model
- **description(= document.getElementById("description")** — Function description
- **execRes(= await fetch("/api/execute", {
      method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ mode, provider, model, description })** — Function execRes
- **execData(= await execRes.json()** — Function execData
- **ans(= document.getElementById("answer")** — Function ans
- **mode(= btn.dataset.mode;
      if (!ALLOWED.includes(mode)** — Function mode
- **providerSelect(= document.getElementById("provider")** — Function providerSelect
- **modelInput(= document.getElementById("model")** — Function modelInput
- **descInput(= document.getElementById("description")** — Function descInput
- **provider(= providerSelect.value;
    const model = modelInput.value;
    fetch("/api/config", {
      method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ provider, model })** — Function provider
- **provider(= providerSelect.value;
    const model = modelInput.value;
    fetch("/api/config", {
      method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ provider, model })** — Function provider

### gui/command.ts

**Exports:** guiCommand

#### Functions

- **guiCommand(opts: { port: number })** — Function guiCommand
- **url(= `http://localhost:${opts.port}`;
  console.log("Starting Atlas GUI...")** — Function url
- **os(= Deno.build.os;
    if (os === "darwin")** — Function os
- **c(= new Deno.Command("open", { args: [url] })** — Function c
- **c(= new Deno.Command("xdg-open", { args: [url] })** — Function c
- **c(= new Deno.Command("cmd", { args: ["/c", "start", url] })** — Function c

### gui/server.ts

**Exports:** startGuiServer

#### Functions

- **ALLOWED(= ["ask", "plan", "agent", "second_brain"] as const;
type Mode = typeof ALLOWED[number];

let selectedMode: Mode = "ask";
let selectedProvider = "lmstudio";
let selectedModel = "";
let description = "";

function response(body: string, status = 200, contentType = "text/html")** — Function ALLOWED
- **readFile(path: string)** — Function readFile
- **data(= await Deno.readTextFile(path)** — Function data
- **startGuiServer(port: number)** — Function startGuiServer
- **root(= new URL("../../", import.meta.url)** — Function root
- **publicDir(= root + "src/gui/public/";
  const logoPath = root + "docu/logo1.png";
  // Initialize defaults from config if available
  try {
    const cfg = await loadConfig()** — Function publicDir
- **url(= new URL(req.url)** — Function url
- **pathname(= url.pathname;

    if (req.method === "GET" && (pathname === "/" || pathname === "/index.html")** — Function pathname
- **data(= await Deno.readFile(logoPath)** — Function data
- **body(= await req.json()** — Function body
- **mode(= body?.mode as Mode;
        if (!ALLOWED.includes(mode)** — Function mode
- **providers(= await llmManager.getAvailableProviders()** — Function providers
- **body(= await req.json()** — Function body
- **prov(= String(body?.provider || "")** — Function prov
- **model(= String(body?.model || "")** — Function model
- **providers(= await llmManager.getAvailableProviders()** — Function providers
- **body(= await req.json()** — Function body
- **body(= await req.json()** — Function body
- **mode(= (body?.mode as Mode)** — Function mode
- **prov(= String(body?.provider || selectedProvider)** — Function prov
- **model(= String(body?.model || selectedModel)** — Function model
- **desc(= String(body?.description || description)** — Function desc
- **cfg(= await loadConfig()** — Function cfg
- **llmCfg(: any = { provider: prov, model };
        if (prov === "lmstudio")** — Function llmCfg
- **vault(= new ObsidianVault(cfg.obsidianVaultPath)** — Function vault
- **results(= await vault.queryVault(desc)** — Function results
- **relevant(= results.slice(0, 3)** — Function relevant
- **context(= relevant.length
            ? `Based on these notes from your vault:\n\n${relevant.map((n, i)** — Function context
- **resp(= await llmManager.chat([{ role: "user", content: prompt }], llmCfg)** — Function resp
- **msg(= e instanceof Error ? e.message : String(e)** — Function msg

### commands/second_brain.ts

**Exports:** SecondBrainOptions, secondBrainCommand

#### Functions

- **secondBrainCommand(query: string, config: AtlasConfig, options: SecondBrainOptions = {})** — Function secondBrainCommand
- **provider(= options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const maxResults = options.maxResults || 3;

  try {
    showInfo(`🧠 Querying second brain: "${query}"`)** — Function provider
- **stop1(= showLoading("Searching Obsidian vault...")** — Function stop1
- **vault(= new ObsidianVault(config.obsidianVaultPath)** — Function vault
- **vaultResults(= await vault.queryVault(query)** — Function vaultResults
- **relevantNotes(= vaultResults.slice(0, maxResults)** — Function relevantNotes
- **stop2(= showLoading("Asking LLM...")** — Function stop2
- **llmConfig(: Partial<LLMConfig> = {
      provider: provider as any, model, };

    if (provider === "lmstudio")** — Function llmConfig
- **context(= relevantNotes.length > 0
      ? `Based on these notes from your vault:\n\n${relevantNotes
        .map((note, i)** — Function context
- **prompt(= `${context}
Please provide a comprehensive answer to: "${query}"

Format your response with:
1. Direct answer
2. Key insights from the notes (if any)** — Function prompt
- **response(= await llmManager.chat(
      [{ role: "user", content: prompt }], llmConfig)** — Function response
- **filePath(= await vault.saveNote({
        title: query.slice(0, 50)** — Function filePath

### commands/agent.ts

**Exports:** AgentOptions, agentCommand

#### Functions

- **agentCommand(goal: string, config: AtlasConfig, options: AgentOptions = {})** — Function agentCommand
- **provider(= options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const useMCP = options.useMCP === true;

  try {
    showInfo(`🎯 Agent Goal: "${goal}"`)** — Function provider
- **maxSteps(= options.maxSteps || 5;

    // Step 1: Decompose the task
    console.log(
      `${cyan("Step 1/3")** — Function maxSteps
- **stop1(= showLoading("Analyzing goal...")** — Function stop1
- **plan(= await decomposeTask(goal, config, { provider, model })** — Function plan
- **task(= plan.tasks[i];
      console.log()** — Function task
- **stop2(= showLoading(
        `Executing: ${task.description.slice(0, 40)** — Function stop2
- **result(= await executeTask(task, config, {
          provider, model, })** — Function result
- **stop3(= showLoading("Generating summary...")** — Function stop3
- **summary(= await summarizeResults(plan, config, {
      provider, model, })** — Function summary
- **vault(= new ObsidianVault(config.obsidianVaultPath)** — Function vault
- **filepath(= await vault.saveNote({
        title: `Agent: ${goal.slice(0, 30)** — Function filepath
- **decomposeTask(goal: string, config: AtlasConfig, options: { provider: string; model: string })** — Function decomposeTask
- **prompt(= `You are an expert project manager. Break down this goal into 3-5 concrete, actionable tasks:

Goal: "${goal}"

Respond with ONLY a JSON object (no markdown, no extra text)** — Function prompt
- **llmConfig(: Partial<LLMConfig> = {
    provider: options.provider as any, model: options.model, };

  if (options.provider === "lmstudio")** — Function llmConfig
- **response(= await llmManager.chat(
    [{ role: "user", content: prompt }], llmConfig)** — Function response
- **parsed(= JSON.parse(response.content)** — Function parsed
- **executeTask(task: Task, config: AtlasConfig, options: { provider: string; model: string })** — Function executeTask
- **prompt(= `Execute this task and provide a detailed result:

Task: ${task.title}
Description: ${task.description}

Provide:
1. What was done
2. Key findings or outputs
3. Next steps if needed`;

  const llmConfig: Partial<LLMConfig> = {
    provider: options.provider as any, model: options.model, };

  if (options.provider === "lmstudio")** — Function prompt
- **response(= await llmManager.chat(
    [{ role: "user", content: prompt }], llmConfig)** — Function response
- **summarizeResults(plan: Plan, config: AtlasConfig, options: { provider: string; model: string })** — Function summarizeResults
- **tasksInfo(= plan.tasks
    .map(t => `- ${t.title}: ${t.status}`)** — Function tasksInfo
- **prompt(= `Summarize the results of executing this plan:

Goal: "${plan.goal}"
Reasoning: "${plan.reasoning}"

Completed Tasks:
${tasksInfo}

Provide:
1. Overall progress and success rate
2. Key achievements
3. Remaining challenges or next steps
4. Recommendations`;

  const llmConfig: Partial<LLMConfig> = {
    provider: options.provider as any, model: options.model, };

  if (options.provider === "lmstudio")** — Function prompt
- **response(= await llmManager.chat(
    [{ role: "user", content: prompt }], llmConfig)** — Function response
- **runMCPAgent(goal: string, config: AtlasConfig, options: { provider: string; model: string; useDockerMCP?: boolean })** — Function runMCPAgent
- **useDocker(= options.useDockerMCP || config.mcp.enabled;
  const stop = showLoading(useDocker ? "Connecting to Docker MCP..." : "Running MCP agent...")** — Function useDocker
- **llmConfig(: Partial<LLMConfig> = {
    provider: options.provider as any, model: options.model, };

  if (options.provider === "lmstudio")** — Function llmConfig
- **dockerMCP(= new DockerMCPClient(
      { serverUrl: config.mcp.serverUrl }, 15)** — Function dockerMCP
- **isAvailable(= await dockerMCP.isAvailable()** — Function isAvailable
- **isDocumentationGoal(= goal.toLowerCase()** — Function isDocumentationGoal
- **docStop(= showLoading("Scanning project for auto-documentation...")** — Function docStop
- **projectDocs(= await autoDocumentProject(Deno.cwd()** — Function projectDocs
- **result(= await mcpClient.runAgent(goal, llmConfig, systemPrompt)** — Function result
- **displayPlan(plan: Plan)** — Function displayPlan

### commands/document.ts

**Exports:** DocumentOptions, documentCommand

#### Functions

- **documentCommand(projectRoot: string, config: AtlasConfig, options: DocumentOptions = {}, )** — Function documentCommand
- **provider(= options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const enhance = options.enhance !== false;
  const outputDir = options.outputDir || "./docs";

  try {
    showInfo("📚 Starting project documentation generation...")** — Function provider
- **docStop(= showLoading("Scanning project files...")** — Function docStop
- **projectDocs(= await autoDocumentProject(projectRoot)** — Function projectDocs
- **baseDocPath(= `${outputDir}/AUTO_GENERATED.md`;
    const fileStop = showLoading(`Saving to ${baseDocPath}...`)** — Function baseDocPath
- **enhanceStop(= showLoading("Enhancing documentation...")** — Function enhanceStop
- **llmConfig(: Partial<LLMConfig> = {
        provider: provider as any, model: model, };

      if (provider === "lmstudio")** — Function llmConfig
- **enhancementPrompt(= `You are a technical documentation expert. Here is auto-generated documentation for a project:

${projectDocs}

Please enhance this documentation by:
1. Adding an overall architecture overview
2. Explaining the purpose of each module
3. Adding usage examples where appropriate
4. Clarifying complex functions
5. Organizing into logical sections

Provide the enhanced documentation in markdown format.`;

      const response = await llmManager.chat(
        [{ role: "user", content: enhancementPrompt }], llmConfig, )** — Function enhancementPrompt
- **enhancedDocPath(= `${outputDir}/DOCUMENTATION.md`;
      const saveStop = showLoading(`Saving enhanced docs to ${enhancedDocPath}...`)** — Function enhancedDocPath

### commands/ask.ts

**Exports:** AskOptions, askCommand

#### Functions

- **askCommand(prompt: string, config: AtlasConfig, options: AskOptions = {})** — Function askCommand
- **provider(= options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;

  try {
    const stopLoading = showLoading("Thinking...")** — Function provider
- **llmConfig(: Partial<LLMConfig> = {
      provider: provider as any, model, temperature: options.temperature ?? config.temperature, maxTokens: options.maxTokens ?? config.maxTokens, };

    // Set provider-specific URLs
    if (provider === "lmstudio")** — Function llmConfig
- **response(= await llmManager.chat(
      [{ role: "user", content: prompt }], llmConfig)** — Function response
- **vault(= new ObsidianVault(config.obsidianVaultPath)** — Function vault
- **filepath(= await vault.saveNote({
        title: prompt.slice(0, 50)** — Function filepath
- **message(= error instanceof Error ? error.message : String(error)** — Function message

### commands/plan.ts

**Exports:** PlanOptions, planCommand

#### Functions

- **planCommand(description: string, config: AtlasConfig, options: PlanOptions = {})** — Function planCommand
- **provider(= options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const depth = options.depth || 2;

  try {
    showInfo(`📋 Creating project plan for: "${description}"`)** — Function provider
- **stop(= showLoading("Generating plan...")** — Function stop
- **llmConfig(: Partial<LLMConfig> = {
      provider: provider as any, model, };

    if (provider === "lmstudio")** — Function llmConfig
- **prompt(= `You are an expert project manager. Create a detailed project plan for:

Project: "${description}"

Provide a JSON response with this exact structure (no markdown)** — Function prompt
- **response(= await llmManager.chat(
      [{ role: "user", content: prompt }], llmConfig)** — Function response
- **checklist(= generateChecklist(plan)** — Function checklist
- **vault(= new ObsidianVault(config.obsidianVaultPath)** — Function vault
- **filepath(= await vault.saveNote({
        title: `Plan: ${plan.title}`, content: `# ${plan.title}

**Description:** ${plan.description}

**Scope:** ${plan.scope}

**Estimated Total Time:** ${plan.estimatedTotalTime}

## Timeline

${plan.tasks
  .map(t => `- **[${t.priority.toUpperCase()** — Function filepath
- **displayPlan(plan: ProjectPlan)** — Function displayPlan
- **prioritySymbol(=
      task.priority === "high"
        ? "🔴"
        : task.priority === "medium"
          ? "🟡"
          : "🟢";
    console.log(
      `${i + 1}. ${prioritySymbol} ${bold(task.title)** — Function prioritySymbol
- **generateChecklist(plan: ProjectPlan)** — Function generateChecklist
- **items(: string[] = [];

  plan.tasks.forEach((task, i)** — Function items

### obsidian/vault.ts

**Exports:** ObsidianNote, ObsidianVault

#### Functions

- **folder(= note.folder || "Dev-Explain";
    const dir = `${this.vaultPath}/${folder}`;

    try {
      await Deno.mkdir(dir, { recursive: true })** — Function folder
- **timestamp(= new Date()** — Function timestamp
- **filename(= `${timestamp}-${this.sanitizeFilename(note.title)** — Function filename
- **filepath(= `${dir}/${filename}`;

    const frontmatter = this.generateFrontmatter(note)** — Function filepath
- **markdown(= `${frontmatter}

${note.content}
`;

    await Deno.writeTextFile(filepath, markdown)** — Function markdown
- **results(: string[] = [];
    
    for await (const entry of Deno.readDir(this.vaultPath)** — Function results
- **content(= await Deno.readTextFile(
            `${this.vaultPath}/${entry.name}`)** — Function content
- **lines(= [
      "---", `title: ${note.title}`, `created: ${(note.created || new Date()** — Function lines

#### Classes

- **ObsidianVault** — Class ObsidianVault

### llms/manager.ts

**Exports:** LLMManager, llmManager

#### Functions

- **providerName(= name || this.defaultProvider;
    return this.providers.get(providerName)** — Function providerName
- **available(: string[] = [];
    for (const [name, provider] of this.providers)** — Function available
- **provider(= this.getProvider(config?.provider)** — Function provider
- **p(= this.getProvider(provider)** — Function p
- **llmManager(= new LLMManager()** — Function llmManager

#### Classes

- **LLMManager** — Class LLMManager

### llms/ollama.ts

**Exports:** OllamaProvider

#### Functions

- **response(= await fetch(`${this.apiUrl}/api/tags`, {
        signal: AbortSignal.timeout(5000)** — Function response
- **startTime(= Date.now()** — Function startTime
- **model(= config?.model || this.model;
    const temperature = config?.temperature ?? this.temperature;

    // Convert messages to prompt format for Ollama
    const prompt = messages
      .map(m => `${m.role}: ${m.content}`)** — Function model
- **response(= await fetch(`${this.apiUrl}/api/generate`, {
      method: "POST", headers: {
        "Content-Type": "application/json", }, body: JSON.stringify({
        model, prompt, temperature, stream: false, })** — Function response
- **data(= await response.json()** — Function data
- **duration(= Date.now()** — Function duration
- **response(= await this.chat([
      { role: "user", content: prompt }, ])** — Function response

### llms/openai.ts

**Exports:** OpenAIProvider, MammothProvider

#### Functions

- **response(= await fetch(`${this.apiUrl}/models`, {
        headers: {
          "Authorization": `Bearer ${this.apiKey}`, }, signal: AbortSignal.timeout(5000)** — Function response
- **startTime(= Date.now()** — Function startTime
- **model(= config?.model || this.model;
    const temperature = config?.temperature ?? this.temperature;
    const maxTokens = config?.maxTokens ?? this.maxTokens;

    const response = await fetch(`${this.apiUrl}/chat/completions`, {
      method: "POST", headers: {
        "Content-Type": "application/json", "Authorization": `Bearer ${this.apiKey}`, }, body: JSON.stringify({
        model, messages, temperature, max_tokens: maxTokens, })** — Function model
- **error(= await response.json()** — Function error
- **data(= await response.json()** — Function data
- **duration(= Date.now()** — Function duration
- **response(= await this.chat([
      { role: "user", content: prompt }, ])** — Function response
- **response(= await fetch(`${this.apiUrl}/models`, {
        headers: {
          "Authorization": `Bearer ${this.apiKey}`, }, signal: AbortSignal.timeout(5000)** — Function response
- **startTime(= Date.now()** — Function startTime
- **model(= config?.model || this.model;
    const temperature = config?.temperature ?? this.temperature;
    const maxTokens = config?.maxTokens ?? this.maxTokens;

    const response = await fetch(`${this.apiUrl}/chat/completions`, {
      method: "POST", headers: {
        "Content-Type": "application/json", "Authorization": `Bearer ${this.apiKey}`, }, body: JSON.stringify({
        model, messages, temperature, max_tokens: maxTokens, })** — Function model
- **error(= await response.json()** — Function error
- **data(= await response.json()** — Function data
- **duration(= Date.now()** — Function duration
- **response(= await this.chat([
      { role: "user", content: prompt }, ])** — Function response

### llms/types.ts

**Exports:** ChatMessage, LLMConfig, ChatResponse, LLMProvider

### llms/lmstudio.ts

**Exports:** LMStudioProvider

#### Functions

- **response(= await fetch(`${this.apiUrl}/v1/models`, {
        signal: AbortSignal.timeout(5000)** — Function response
- **startTime(= Date.now()** — Function startTime
- **model(= config?.model || this.model;
    const temperature = config?.temperature ?? this.temperature;
    const maxTokens = config?.maxTokens ?? this.maxTokens;

    const response = await fetch(`${this.apiUrl}/v1/chat/completions`, {
      method: "POST", headers: {
        "Content-Type": "application/json", }, body: JSON.stringify({
        model, messages, temperature, max_tokens: maxTokens, })** — Function model
- **data(= await response.json()** — Function data
- **duration(= Date.now()** — Function duration
- **response(= await this.chat([
      { role: "user", content: prompt }, ])** — Function response

