This prototype addresses the critical problem of **Agent Memory and Context Management Challenges** in the agentic AI community. Developers frequently struggle with ensuring proper storage path configuration, handling access permissions, and effectively managing context, especially when agents interact with various tools and external services. This leads to agents losing information, failing to recall past interactions, or being unable to utilize learned knowledge consistently across sessions and environments.

This project, named `AgentContextManager`, provides a **Go service** designed to act as a central, persistent memory and context store for agents. We chose a Go service for its excellent concurrency primitives, small binary size, fast startup times, and robust HTTP server capabilities, making it ideal for a high-performance, continuously available backend for agent systems. Its strong typing and compiled nature also reduce runtime errors, crucial for reliable infrastructure components.

The core idea is to externalize agent memory from individual agent processes, allowing multiple agents or multiple instances of the same agent to share and persist context reliably. It handles secure storage, context versioning, and tool-specific memory segregation.

**Setup and Usage (Zero API Keys Required):**

1.  **Prerequisites:** Go (version 1.18 or higher)
2.  **Clone the repository:**
    ```bash
    git clone <this-repo-url>
    cd agent-context-manager
    ```
3.  **Run the service:**
    ```bash
    go run main.go
    ```
    The service will start on `http://localhost:8080`.

4.  **Interact with the service (using `curl`):**

    *   **Store Agent Context:**
        ```bash
        curl -X POST -H "Content-Type: application/json" -d '{
            "agent_id": "my-tool-agent-v1",
            "interaction_id": "session-123",
            "context_type": "conversation",
            "data": "User asked about the weather in London. Agent responded with current temperature."
        }' http://localhost:8080/context
        ```

    *   **Store Tool-Specific Memory:**
        ```bash
        curl -X POST -H "Content-Type: application/json" -d '{
            "agent_id": "my-tool-agent-v1",
            "interaction_id": "session-123",
            "context_type": "tool_memory",
            "tool_name": "weather_api",
            "data": "Last successful weather query: city=London, unit=celsius, timestamp=2023-10-27T10:00:00Z"
        }' http://localhost:8080/context
        ```

    *   **Retrieve Agent Context:**
        ```bash
        curl http://localhost:8080/context?agent_id=my-tool-agent-v1&interaction_id=session-123&context_type=conversation
        ```
        (You'll get a list of all matching contexts)

    *   **Retrieve Tool-Specific Memory:**
        ```bash
        curl http://localhost:8080/context?agent_id=my-tool-agent-v1&interaction_id=session-123&context_type=tool_memory&tool_name=weather_api
        ```

    *   **Retrieve All Context for an Agent:**
        ```bash
        curl http://localhost:8080/context?agent_id=my-tool-agent-v1
        ```

This prototype does not involve any LLM API calls. It is purely an infrastructure component for managing agent memory and context, independent of the underlying LLM provider. Therefore, no optional LLM adapter is provided or needed.
