# Event Ingestor Architecture

## Ingest Flow Sequence Diagram

```mermaid
sequenceDiagram
    participant Client as API Client
    participant Service as IngestorService
    participant Channel as EventChannel
    participant Worker as Worker (The goroutine)
    participant Ticker as Ticker (Rate limiter)
    participant Redis as RedisRepository

    Note over Client, Channel: Synchronous Ingest Phase
    Client->>Service: Request Ingest(Event)
    
    alt Channel is Full
        Service--xChannel: Non-blocking Push Failed
        Service-->>Client: Return Error ("buffer full")
    else Channel has Space
        Service->>Channel: Push Event
        Service-->>Client: Return 201 Created (Accepted)
    end

    Note over Channel, Redis: Asynchronous Processing Phase
    
    loop Worker Loop
        Worker->>Channel: Select event := <-p.eventChan
        activate Worker
        
        Worker->>Ticker: Wait for <-ticker.C
        Ticker-->>Worker: Tick Signal
        
        Worker->>Redis: repo.Save(ctx, event)
        activate Redis
        Redis-->>Worker: Return error/nil
        deactivate Redis
        
        deactivate Worker
    end
```
