import { appConfig } from '../../vite.config.ts'
import { routes } from './routes.ts'

export default appConfig({ directory: import.meta.dirname, routes })
