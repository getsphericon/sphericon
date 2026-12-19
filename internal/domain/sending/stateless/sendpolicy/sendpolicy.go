// Package sendpolicy holds what decides how an Outbound message is sent and retried (ADR 0312): the
// retry policy of a Hold and a Deferral, the Frequency cap's decision over the standings of the
// Destinations, the kind policy of a message kind and the Sending window's judgement. It reads and
// writes nothing: the time and the jitter are arguments, and outboundmessages (the shell) gathers
// the facts, calls it and applies what it returns.
package sendpolicy
