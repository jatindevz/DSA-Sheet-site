import type { Client } from "openapi-fetch";
import type { components, paths } from "#lib/server/schema.d.ts";
declare global {
  namespace App {
    interface Locals {
      api: Client<paths>;
      firstReviews?: Promise<components["schemas"]["Reviews"]>;
      member: boolean;
      local: boolean;
    }
  }
}
export {};
