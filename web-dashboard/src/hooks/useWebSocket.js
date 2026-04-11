import { useEffect, useState } from 'react';

export default function useWebSocket(url) {
    const [data, setData] = useState(null);

    useEffect(() => {
        // Mock WebSocket for now
        console.log(`Connecting to WebSocket: ${url}`);
        const interval = setInterval(() => {
            setData({ message: "New analysis result available", timestamp: Date.now() });
        }, 5000);
        return () => clearInterval(interval);
    }, [url]);

    return data;
}
