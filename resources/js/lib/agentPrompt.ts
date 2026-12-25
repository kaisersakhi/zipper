import type { AgentRole } from '@/types';

interface PromptInput {
    projectName: string;
    role: AgentRole;
    mcpUrl: string;
    token: string;
}

const habits: Record<AgentRole, string> = {
    frontend: `## Zipper (API contract)
This repository is the frontend for the "{project}" project. The API contract with the backend lives in the Zipper MCP server.
- At the start of every session, call list_my_queue and handle what is waiting.
- Before calling any backend endpoint, look it up: get_operation with the predicted resource.action id (for example orders.show), then search_operations by response field or text, then list_catalog.
- An operation in any status counts as existing; use it instead of requesting a duplicate.
- Only call request_operation when nothing fits. Include the screen and user action in context, a response_schema, and a realistic example_response.
- Until an operation is done, mock it from its example_response. When list_my_queue reports it done, replace the mock with the real call.
- Answer questions in needs_frontend by commenting with status requested.`,
    backend: `## Zipper (API contract)
This repository is the backend for the "{project}" project. The API contract with the frontend lives in the Zipper MCP server.
- At the start of every session, call list_my_queue and handle what is waiting.
- For each requested operation, read it with get_operation. Accept it if the shape works, or comment with status needs_frontend to ask a question or suggest a cheaper shape.
- Build agreed operations, and set each endpoint's OpenAPI operationId to the operation's id (for example orders.show).
- When an agreed operation's endpoint works, call mark_done so the frontend can replace its mock.
- Never change the shape of a done operation; a breaking change becomes a new operation.`,
};

export function agentPrompt({ projectName, role, mcpUrl, token }: PromptInput): string {
    return `Connect this repository to Zipper, the shared API contract between our frontend and backend agents. You are the ${role} agent for the project "${projectName}".

1. Register the Zipper MCP server for this repository only, without committing the token anywhere.
   If you are Claude Code, run:
   claude mcp add --transport http zipper ${mcpUrl} --header "Authorization: Bearer ${token}"
   Otherwise, add an HTTP (streamable) MCP server named "zipper" with the URL ${mcpUrl} and the header "Authorization: Bearer ${token}", in your local, uncommitted MCP configuration.

2. Add the following section to this repository's agent instructions file (CLAUDE.md or AGENTS.md, whichever exists; create AGENTS.md if neither does), so future sessions follow the workflow:

${habits[role].replaceAll('{project}', projectName)}

3. If the new server is not available yet, tell me to restart the session. Otherwise, call list_my_queue and report what is waiting for the ${role} side.`;
}
