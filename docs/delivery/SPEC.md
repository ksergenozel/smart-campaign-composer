# Delivery spec

- Asynchronous work sends approved messages to a mock provider, only for users with consent on that channel.
- At most 100 messages/s per channel. Define retry behavior, prevent duplicates, and let the provider exercise errors, latency and 429.

**Bonus:** Scheduled delivery.
