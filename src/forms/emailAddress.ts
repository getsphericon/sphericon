import { z } from 'zod'

// emailAddress is an address as the browser's email input accepts it (the HTML rule, zod's
// html5Email), which a SaveForm no longer checks natively (noValidate). It takes what the server
// takes and the contract's own email check refuses, such as a punycode domain
// (user@xn--e1afmkfd.xn--p1ai). Left blank, it shows "This field is required" (src/i18n.ts).
export const emailAddress = z.email({ pattern: z.regexes.html5Email })
