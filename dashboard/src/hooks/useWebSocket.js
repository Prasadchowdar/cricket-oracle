import { useEffect, useRef } from "react";
import { useOracleStore } from "../store/useOracleStore";

const retrySchedule = [1000, 2000, 5000, 10000, 30000];
const wsUrl = "ws://localhost:8080/ws";

export const useWebSocket = () => {
  const handleWebSocketEvent = useOracleStore((state) => state.handleWebSocketEvent);
  const setConnected = useOracleStore((state) => state.setConnected);
  const retryRef = useRef(0);
  const timeoutRef = useRef(null);

  useEffect(() => {
    let socket;
    let disposed = false;

    const connect = () => {
      socket = new WebSocket(wsUrl);

      socket.onopen = () => {
        retryRef.current = 0;
        setConnected(true);
      };

      socket.onmessage = (message) => {
        try {
          handleWebSocketEvent(JSON.parse(message.data));
        } catch (error) {
          console.error("Invalid websocket payload", error);
        }
      };

      socket.onclose = () => {
        setConnected(false);
        if (disposed) {
          return;
        }
        const wait = retrySchedule[Math.min(retryRef.current, retrySchedule.length - 1)];
        retryRef.current += 1;
        timeoutRef.current = window.setTimeout(connect, wait);
      };

      socket.onerror = () => {
        socket.close();
      };
    };

    connect();

    return () => {
      disposed = true;
      setConnected(false);
      if (timeoutRef.current) {
        window.clearTimeout(timeoutRef.current);
      }
      if (socket && socket.readyState < WebSocket.CLOSING) {
        socket.close();
      }
    };
  }, [handleWebSocketEvent, setConnected]);
};
