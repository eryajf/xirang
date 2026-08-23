import {
  DEMO_DEPARTMENTS,
  DEMO_DEPARTMENT_TREE,
  DEMO_USERS,
  fetchDemoUserList
} from '../src/views/examples/shared/demo-users'
import { createTimerRegistry } from '../src/views/examples/shared/timer-registry'

const assert = (condition: unknown, message: string): asserts condition => {
  if (!condition) throw new Error(message)
}

const requiredFields = [
  'userName',
  'nickName',
  'userGender',
  'userPhone',
  'userEmail',
  'department',
  'status',
  'createTime',
  'avatar'
] as const

assert(DEMO_USERS.length === 18, 'demo users must contain exactly 18 stable records')
assert(
  new Set(DEMO_USERS.map(({ id }) => id)).size === DEMO_USERS.length,
  'demo user ids must be unique'
)
for (const user of DEMO_USERS) {
  for (const field of requiredFields) {
    assert(Boolean(user[field]), `demo user ${user.id} is missing ${field}`)
  }
  assert(Number.isInteger(user.id) && user.id > 0, `demo user has invalid id: ${user.id}`)
  assert(user.score >= 1 && user.score <= 5, `demo user ${user.id} has invalid score`)
}

const fixtureDepartments = [...new Set(DEMO_USERS.map(({ department }) => department))].sort()
const configuredDepartments = [...DEMO_DEPARTMENTS].sort()
const treeDepartments = DEMO_DEPARTMENT_TREE.map(({ label }) => label).sort()
assert(
  JSON.stringify(fixtureDepartments) === JSON.stringify(configuredDepartments),
  'fixture department set must equal the shared filter set'
)
assert(
  JSON.stringify(treeDepartments) === JSON.stringify(configuredDepartments),
  'tree root department set must equal the shared filter set'
)

const firstPage = await fetchDemoUserList({ current: 1, size: 5 })
assert(firstPage.records.length === 5 && firstPage.total === DEMO_USERS.length, 'pagination failed')
const secondPage = await fetchDemoUserList({ current: 2, size: 5 })
assert(secondPage.records.length === 5 && secondPage.current === 2, 'second-page pagination failed')
assert(
  secondPage.records.every((user) => !firstPage.records.some(({ id }) => id === user.id)),
  'pagination pages must not overlap'
)

const target = DEMO_USERS[0]
for (const query of [
  { name: target.nickName },
  { username: target.userName },
  { phone: target.userPhone.slice(-4) },
  { email: target.userEmail },
  { status: target.status },
  { department: target.department }
]) {
  const result = await fetchDemoUserList(query)
  assert(result.total > 0, `filter returned no data: ${JSON.stringify(query)}`)
}

for (const department of DEMO_DEPARTMENTS) {
  const result = await fetchDemoUserList({ department })
  assert(result.total > 0, `department ${department} must contain demo users`)
  assert(
    result.records.every((user) => user.department === department),
    `department filter leaked records for ${department}`
  )
}

const dateRange = await fetchDemoUserList({ startTime: '2026-03-01', endTime: '2026-03-31' })
assert(dateRange.total > 0, 'date range should contain demo users')
assert(
  dateRange.records.every(
    (user) => user.createTime >= '2026-03-01' && user.createTime <= '2026-03-31 23:59:59'
  ),
  'date range returned an out-of-range record'
)
const startOnly = await fetchDemoUserList({ startTime: '2026-07-01' })
assert(
  startOnly.total > 0 && startOnly.records.every((user) => user.createTime >= '2026-07-01'),
  'startTime filtering failed'
)
const endOnly = await fetchDemoUserList({ endTime: '2026-02-28' })
assert(
  endOnly.total > 0 && endOnly.records.every((user) => user.createTime <= '2026-02-28 23:59:59'),
  'endTime filtering failed'
)
const excludedRange = await fetchDemoUserList({ startTime: '2027-01-01' })
assert(excludedRange.total === 0, 'out-of-range date query must be empty')

let nextTimerID = 0
const timerCallbacks = new Map<number, () => void>()
const timers = createTimerRegistry<number>({
  setTimeout: (handler) => {
    const timerID = ++nextTimerID
    timerCallbacks.set(timerID, handler)
    return timerID
  },
  clearTimeout: (timerID) => timerCallbacks.delete(timerID)
})
let timerRan = false
timers.schedule(() => {
  timerRan = true
}, 1000)
assert(timers.size === 1, 'timer registry must track scheduled work')
timers.clearAll()
timerCallbacks.forEach((handler) => handler())
assert(timers.size === 0 && !timerRan, 'cleared timer must not run after lifecycle cleanup')

timers.schedule(() => {
  timerRan = true
}, 1)
const scheduledHandler = timerCallbacks.values().next().value
assert(scheduledHandler, 'timer scheduler did not retain the callback')
scheduledHandler()
assert(timerRan && timers.size === 0, 'completed timer must remove itself from the registry')

console.log(`demo-data and lifecycle check passed (${DEMO_USERS.length} users)`)
