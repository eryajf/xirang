export interface TimerScheduler<TimerID> {
  setTimeout(handler: () => void, delay: number): TimerID
  clearTimeout(timerID: TimerID): void
}

export function createTimerRegistry<TimerID>(scheduler: TimerScheduler<TimerID>) {
  const pending = new Set<TimerID>()

  const schedule = (handler: () => void, delay: number) => {
    const timerID = scheduler.setTimeout(() => {
      pending.delete(timerID)
      handler()
    }, delay)
    pending.add(timerID)
    return timerID
  }

  const clearAll = () => {
    pending.forEach((timerID) => scheduler.clearTimeout(timerID))
    pending.clear()
  }

  return {
    schedule,
    clearAll,
    get size() {
      return pending.size
    }
  }
}
