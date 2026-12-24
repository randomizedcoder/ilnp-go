// Package ilnp provides the value types of the Identifier-Locator Network
// Protocol (RFC 6740-6744): 64-bit node identifiers, 64- and 32-bit locators,
// and the identifier-locator vector (I-LV) an ILNPv6 node writes where IPv6
// carries an address.
//
// An I-LV has the same width as an IPv6 address, but sending to one is not
// ILNP communication by itself: that needs ILNP support in the kernel. This
// package only does the arithmetic.
//
// The DNS records that publish these values live in package dnsrr.
package ilnp
