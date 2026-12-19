import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import Ajv from "ajv";
import addFormats from "ajv-formats";

const project = JSON.parse(readFileSync(new URL("../../vercel.json", import.meta.url)));
const schema = process.argv[2]
  ? JSON.parse(readFileSync(process.argv[2]))
  : await fetch("https://openapi.vercel.sh/vercel.json", {
      signal: AbortSignal.timeout(15000),
    }).then((response) => {
      assert(response.ok, "Vercel schema unavailable");
      return response.json();
    });
// Vercel labels its schema draft-04 but uses numeric exclusiveMinimum (draft-06+).
// Use Ajv's draft-07 semantics and keep every constraint in the published schema.
delete schema.$schema;
const validator = new Ajv({ strict: false, allErrors: true });
addFormats(validator);
assert(validator.validate(schema, project), validator.errorsText());
// The dashboard selects Services. Vercel rejects ambiguous project-wide
// build options even when the published JSON schema accepts them.
for (const key of ["framework", "buildCommand", "installCommand", "devCommand",
  "ignoreCommand", "outputDirectory", "functions"]) {
  assert(!Object.hasOwn(project, key), `Configure ${key} on the relevant service`);
}
assert.deepEqual(project.rewrites, [{ source: "/(.*)", destination: { service: "web" } }]);
assert.deepEqual(project.services.web.bindings, [
  { type: "service", service: "gateway", format: "url", env: "REVISIT_GATEWAY_URL" }
]);
assert.equal(project.services.gateway.framework, "go");
assert.equal(project.services.web.framework, "sveltekit");
assert.equal(project.services.web.buildCommand, "npm run build:vercel");
console.log("Vercel schema validated. Only the web service has a public route.");
