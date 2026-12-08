import { z } from 'zod'

// requiredText is a text a form asks for where the contract takes any string (a password, a code
// typed to prove something): left blank, it shows "This field is required" (the error map of
// src/i18n.ts) under its field, and the form sends nothing. A SaveForm validates nothing natively,
// so the input's `required` only marks the field.
export const requiredText = z.string().min(1)
