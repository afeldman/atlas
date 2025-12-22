#!/usr/bin/env python3
"""
Atlas MCP Server - Docker-based tool execution
FastAPI server providing file operations, command execution, and git operations
"""

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import Optional, Dict, Any
import os
import subprocess
import json

app = FastAPI(title="Atlas MCP Server", version="1.0.0")

# CORS for Atlas client
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Request/Response models
class ToolRequest(BaseModel):
    name: str
    input: Dict[str, Any]

class ToolResponse(BaseModel):
    isError: bool
    content: str

# Tool implementations
def read_file(path: str) -> ToolResponse:
    """Read file contents"""
    try:
        # Security: prevent path traversal
        abs_path = os.path.abspath(path)
        workspace = os.getenv("WORKSPACE_ROOT", "/workspace")
        if not abs_path.startswith(os.path.abspath(workspace)):
            return ToolResponse(
                isError=True,
                content=f"Access denied: {path} is outside workspace"
            )
        
        with open(abs_path, 'r', encoding='utf-8') as f:
            content = f.read()
        
        return ToolResponse(isError=False, content=content)
    except FileNotFoundError:
        return ToolResponse(isError=True, content=f"File not found: {path}")
    except Exception as e:
        return ToolResponse(isError=True, content=f"Error reading file: {str(e)}")

def write_file(path: str, content: str) -> ToolResponse:
    """Write content to file"""
    try:
        # Security: prevent path traversal
        abs_path = os.path.abspath(path)
        workspace = os.getenv("WORKSPACE_ROOT", "/workspace")
        if not abs_path.startswith(os.path.abspath(workspace)):
            return ToolResponse(
                isError=True,
                content=f"Access denied: {path} is outside workspace"
            )
        
        # Create directories if needed
        os.makedirs(os.path.dirname(abs_path), exist_ok=True)
        
        with open(abs_path, 'w', encoding='utf-8') as f:
            f.write(content)
        
        return ToolResponse(
            isError=False,
            content=f"Successfully wrote {len(content)} bytes to {path}"
        )
    except Exception as e:
        return ToolResponse(isError=True, content=f"Error writing file: {str(e)}")

def list_files(path: str = ".") -> ToolResponse:
    """List files in directory"""
    try:
        abs_path = os.path.abspath(path)
        workspace = os.getenv("WORKSPACE_ROOT", "/workspace")
        if not abs_path.startswith(os.path.abspath(workspace)):
            return ToolResponse(
                isError=True,
                content=f"Access denied: {path} is outside workspace"
            )
        
        if not os.path.isdir(abs_path):
            return ToolResponse(isError=True, content=f"Not a directory: {path}")
        
        files = []
        for item in os.listdir(abs_path):
            item_path = os.path.join(abs_path, item)
            if os.path.isdir(item_path):
                files.append(f"{item}/")
            else:
                size = os.path.getsize(item_path)
                files.append(f"{item} ({size} bytes)")
        
        return ToolResponse(isError=False, content="\n".join(files))
    except Exception as e:
        return ToolResponse(isError=True, content=f"Error listing directory: {str(e)}")

def run_command(command: str, cwd: Optional[str] = None) -> ToolResponse:
    """Execute shell command"""
    try:
        workspace = os.getenv("WORKSPACE_ROOT", "/workspace")
        work_dir = os.path.abspath(cwd if cwd else workspace)
        
        if not work_dir.startswith(os.path.abspath(workspace)):
            return ToolResponse(
                isError=True,
                content=f"Access denied: working directory outside workspace"
            )
        
        # Security: block dangerous commands
        dangerous = ["rm -rf /", "dd if=", "mkfs", "> /dev/"]
        if any(d in command for d in dangerous):
            return ToolResponse(
                isError=True,
                content=f"Command blocked for security reasons"
            )
        
        result = subprocess.run(
            command,
            shell=True,
            cwd=work_dir,
            capture_output=True,
            text=True,
            timeout=30
        )
        
        output = result.stdout if result.returncode == 0 else result.stderr
        return ToolResponse(
            isError=result.returncode != 0,
            content=output or f"Command exited with code {result.returncode}"
        )
    except subprocess.TimeoutExpired:
        return ToolResponse(isError=True, content="Command timeout (30s)")
    except Exception as e:
        return ToolResponse(isError=True, content=f"Error executing command: {str(e)}")

def read_git(command: str) -> ToolResponse:
    """Execute git command"""
    try:
        workspace = os.getenv("WORKSPACE_ROOT", "/workspace")
        
        # Only allow safe git commands
        allowed = ["status", "log", "diff", "show", "branch", "remote"]
        if not any(command.startswith(f"git {cmd}") for cmd in allowed):
            return ToolResponse(
                isError=True,
                content=f"Git command not allowed: {command}"
            )
        
        result = subprocess.run(
            command,
            shell=True,
            cwd=workspace,
            capture_output=True,
            text=True,
            timeout=10
        )
        
        output = result.stdout if result.returncode == 0 else result.stderr
        return ToolResponse(
            isError=result.returncode != 0,
            content=output or f"Git command exited with code {result.returncode}"
        )
    except Exception as e:
        return ToolResponse(isError=True, content=f"Error executing git command: {str(e)}")

# API endpoints
@app.get("/")
async def root():
    """Health check"""
    return {
        "status": "ok",
        "service": "Atlas MCP Server",
        "version": "1.0.0",
        "workspace": os.getenv("WORKSPACE_ROOT", "/workspace")
    }

@app.get("/tools")
async def list_tools():
    """List available tools"""
    return {
        "tools": [
            {
                "name": "read_file",
                "description": "Read file contents",
                "inputSchema": {
                    "type": "object",
                    "properties": {
                        "path": {"type": "string", "description": "File path to read"}
                    },
                    "required": ["path"]
                }
            },
            {
                "name": "write_file",
                "description": "Write content to file",
                "inputSchema": {
                    "type": "object",
                    "properties": {
                        "path": {"type": "string", "description": "File path to write"},
                        "content": {"type": "string", "description": "Content to write"}
                    },
                    "required": ["path", "content"]
                }
            },
            {
                "name": "list_files",
                "description": "List files in directory",
                "inputSchema": {
                    "type": "object",
                    "properties": {
                        "path": {"type": "string", "description": "Directory path"}
                    }
                }
            },
            {
                "name": "run_command",
                "description": "Execute shell command",
                "inputSchema": {
                    "type": "object",
                    "properties": {
                        "command": {"type": "string", "description": "Shell command to execute"},
                        "cwd": {"type": "string", "description": "Working directory"}
                    },
                    "required": ["command"]
                }
            },
            {
                "name": "read_git",
                "description": "Execute git command (read-only)",
                "inputSchema": {
                    "type": "object",
                    "properties": {
                        "command": {"type": "string", "description": "Git command"}
                    },
                    "required": ["command"]
                }
            }
        ]
    }

@app.post("/execute", response_model=ToolResponse)
async def execute_tool(request: ToolRequest):
    """Execute tool"""
    tool_name = request.name
    tool_input = request.input
    
    if tool_name == "read_file":
        return read_file(tool_input.get("path", ""))
    elif tool_name == "write_file":
        return write_file(
            tool_input.get("path", ""),
            tool_input.get("content", "")
        )
    elif tool_name == "list_files":
        return list_files(tool_input.get("path", "."))
    elif tool_name == "run_command":
        return run_command(
            tool_input.get("command", ""),
            tool_input.get("cwd")
        )
    elif tool_name == "read_git":
        return read_git(tool_input.get("command", ""))
    else:
        raise HTTPException(status_code=400, detail=f"Unknown tool: {tool_name}")

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
