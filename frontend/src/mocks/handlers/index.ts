import { adminHandlers } from './admin'
import { aiHandlers } from './ai'
import { achievementHandlers } from './achievements'
import { advisorHandlers } from './advisor'
import { authHandlers } from './auth'
import { eventHandlers } from './events'
import { healthHandlers } from './health'
import { importHandlers } from './import'
import { notificationHandlers } from './notifications'
import { reportHandlers } from './reports'
import { riskModelHandlers } from './riskModel'
import { scheduleHandlers } from './schedule'
import { settingsHandlers } from './settings'
import { staffHandlers } from './staff'
import { structureHandlers } from './structure'
import { teacherHandlers } from './teacher'
import { studentHandlers } from './student'
import { uploadHandlers } from './uploads'

export const handlers = [
  ...structureHandlers, // first: its lists replace the read-only ones below
  ...healthHandlers,
  ...authHandlers,
  ...studentHandlers,
  ...achievementHandlers,
  ...eventHandlers,
  ...uploadHandlers,
  ...advisorHandlers,
  ...aiHandlers,
  ...teacherHandlers,
  ...staffHandlers,
  ...adminHandlers,
  ...settingsHandlers,
  ...riskModelHandlers,
  ...importHandlers,
  ...reportHandlers,
  ...scheduleHandlers,
  ...notificationHandlers,
]
