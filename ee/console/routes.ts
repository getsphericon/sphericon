import { physical, rootRoute } from '@tanstack/virtual-file-routes'

// The core's routes and, over them, this directory's: a file here sits at the path it would have in
// src/routes, and joins the layouts there.
export const routes = rootRoute('__root.tsx', [physical('.'), physical('../../ee/console/routes')])
