import { useEffect, useRef, useState, useCallback } from 'react'

export default function useWebSocket() {
  const wsRef = useRef(null)
  const [players, setPlayers] = useState([])
  const [gameState, setGameState] = useState(null)
  const [error, setError] = useState(null)
  const [connected, setConnected] = useState(false)

  const connect = useCallback(() => {
    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${protocol}//${location.host}/ws`)

    ws.onopen = () => {
      setConnected(true)
      setError(null)
    }

    ws.onmessage = (event) => {
      const msg = JSON.parse(event.data)
      switch (msg.type) {
        case 'player_list':
          setPlayers(msg.players)
          break
        case 'game_started':
          setPlayers(msg.players)
          setGameState(msg.state)
          break
        case 'error':
          setError(msg.message)
          break
      }
    }

    ws.onclose = () => {
      setConnected(false)
    }

    wsRef.current = ws
  }, [])

  const joinRoom = useCallback((roomCode, playerName) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({
        type: 'join_room',
        room_code: roomCode,
        player_name: playerName,
      }))
    }
  }, [])

  const startGame = useCallback((roomCode) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({
        type: 'start_game',
        room_code: roomCode,
      }))
    }
  }, [])

  const disconnect = useCallback(() => {
    wsRef.current?.close()
  }, [])

  useEffect(() => {
    return () => wsRef.current?.close()
  }, [])

  return { connect, joinRoom, startGame, disconnect, players, gameState, error, connected }
}
