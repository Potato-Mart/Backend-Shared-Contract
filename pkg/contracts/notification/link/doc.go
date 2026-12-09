// Package link defines typed destinations for authored notification content.
// A target names what a customer lands on, not a URL: each client resolves it
// to its own route (an in-app screen or a localized web path). Notification
// owns validation of targets against the channel and the referenced records.
package link
