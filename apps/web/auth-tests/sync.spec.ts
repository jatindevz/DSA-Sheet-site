import { randomUUID } from "node:crypto";
import { test, expect, type Page } from "@playwright/test";

const inbox = "http://127.0.0.1:55443/api/v1";
type Message = { ID: string; To: { Address: string }[] };
async function messages(email: string) {
  const data = await (await fetch(inbox + "/messages?limit=100")).json();
  return (data.messages as Message[]).filter((m) =>
    m.To.some((address) => address.Address === email),
  );
}

async function signIn(page: Page, email: string, path = "/sheets") {
  const prior = (await messages(email)).map((m) => m.ID);
  await page.goto(path);
  await page.getByRole("link", { name: "Sign in", exact: true }).click();
  await expect(
    page.getByRole("banner").getByRole("link", { name: "Dsaconsole", exact: true }),
  ).toHaveAttribute("href", "/");
  await expect(
    page.getByRole("heading", { name: "Sign in to Dsaconsole" }),
  ).toBeVisible();
  await page.getByLabel("Email address").fill(email);
  await page.getByRole("button", { name: "Email me a sign-in link" }).click();
  await expect(
    page.getByRole("heading", { name: "Check your inbox" }),
  ).toBeVisible();
  let id = "";
  await expect
    .poll(async () => {
      id = (await messages(email)).find((m) => !prior.includes(m.ID))?.ID ?? "";
      return !!id;
    })
    .toBe(true);
  const mail = await (await fetch(inbox + "/message/" + id)).json();
  const link = mail.HTML.match(
    /href="(http:\/\/127\.0\.0\.1:55442\/verify\?[^"]+)"/,
  )?.[1]?.replaceAll("&amp;", "&");
  if (!link) throw Error("Missing local verification link");
  await page.goto(link);
  await expect(page).toHaveURL("http://127.0.0.1:5175" + path);
  const cookies = await page.context().cookies();
  const session = cookies.find((c) => c.name === "revisit_test");
  expect(session?.httpOnly).toBeTruthy();
  expect(cookies.some((c) => c.name.includes("login"))).toBe(false);
  expect(cookies.some((c) => c.name === "revisit_test_guest")).toBe(false);
}
test("guest and account solves merge across devices without replacing notes or the account plan", async ({
  browser,
  page,
}) => {
  const email = randomUUID() + "@example.com";
  await signIn(page, email);
  const menu = page.getByRole("navigation", { name: "Practice sheets" });
  await page
    .getByRole("button", { name: "Mark solved · Two Sum", exact: true })
    .click();
  await expect(menu.getByText("1 / 359 solved")).toBeVisible();
  await page.getByRole("link", { name: "Notes for Two Sum" }).click();
  await page.getByRole("textbox").fill("Remember the complement");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(page.getByText("Note saved", { exact: true })).toBeVisible();
  await page.goto("/account");
  await expect(page.getByText(email)).toBeVisible();
  await page.getByLabel("Daily goal").selectOption("6");
  await page.getByRole("button", { name: "Save plan" }).click();
  await expect(page).toHaveURL(/\/today/);
  const second = await browser.newPage({
    viewport: { width: 390, height: 820 },
  });
  await second.goto("/sheets");
  await second
    .getByRole("button", { name: "Mark solved · Two Sum", exact: true })
    .click();
  await expect(second.getByRole("status")).toContainText("Next review");
  await second.getByRole("link", { name: "Notes for Two Sum" }).click();
  await second.getByRole("textbox").fill("Guest phone hint");
  await second.getByRole("button", { name: "Save note" }).click();
  await expect(second.getByText("Note saved", { exact: true })).toBeVisible();
  await signIn(second, email, "/today");
  await expect(second.getByText("Reviews up to date")).toBeVisible();
  await expect(second.getByText("Two Sum", { exact: true })).toHaveCount(0);
  await second.goto("/account");
  await expect(second.getByLabel("Daily goal")).toHaveValue("6");
  await second.goto("/sheets?sheet=striver");
  await second.getByRole("link", { name: "2Sum Problem", exact: true }).click();
  await expect(second.getByRole("textbox")).toHaveValue(
    "Remember the complement",
  );
  await expect(
    second.getByText("Guest phone hint", { exact: true }),
  ).toBeVisible();
  await second.getByRole("textbox").fill("Updated on phone");
  await second.getByRole("button", { name: "Save note" }).click();
  await expect(second.getByText("Note saved", { exact: true })).toBeVisible();
  await page.goto(second.url());
  await expect(page.getByRole("textbox")).toHaveValue("Updated on phone");
  await expect(
    page.getByText("Guest phone hint", { exact: true }),
  ).toBeVisible();
  const other = await browser.newPage();
  await signIn(other, randomUUID() + "@example.com");
  await expect(
    other
      .getByRole("navigation", { name: "Practice sheets" })
      .getByText("0 / 50 solved", { exact: true }),
  ).toBeVisible();
  await other.goto(second.url());
  await expect(other.getByRole("textbox")).toHaveValue("");
  await expect(other.getByText("Guest phone hint")).toHaveCount(0);
  await expect(
    other.getByRole("heading", { name: "Record a result" }),
  ).toBeVisible();
  await other.goto("/today");
  await expect(other.getByText("Reviews up to date")).toHaveCount(0);
  await other.close();
  await page.goto("/account");
  const old = await page.context().cookies();
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page).toHaveURL(/\/sheets$/);
  await page.context().addCookies(old);
  await page.goto("/sheets");
  await expect(
    page.getByRole("link", { name: "Sign in", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Mark solved · Two Sum", exact: true }),
  ).toBeVisible();
  expect(
    (await page.context().cookies()).some((c) => c.name === "revisit_test"),
  ).toBe(false);
  await second.goto("/history");
  await expect(second.getByText("Two Sum", { exact: true })).toHaveCount(2);
  await expect(second.locator(".summary strong").first()).toHaveText("1");
  await second.close();
});
test("invalid links offer guest access and deep links remain public", async ({
  page,
}) => {
  await page.goto("/auth/callback?code=fake");
  await expect(page.getByRole("alert")).toContainText("different browser");
  await page.getByRole("link", { name: "Continue as guest" }).click();
  await expect(page).toHaveURL(/\/sheets$/);
  await page.goto("/sheets?sheet=babbar");
  await expect(
    page.getByRole("heading", { name: "Love Babbar 450" }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/sign-in\?next=/);
  await expect(
    page.getByRole("link", { name: "Continue as guest" }),
  ).toHaveAttribute("href", "/sheets?sheet=babbar");
  if (process.env.SIGN_IN_SHOTS)
    await page.screenshot({ path: "../../.local/sign-in-desktop.png" });
  await page.setViewportSize({ width: 360, height: 780 });
  if (process.env.SIGN_IN_SHOTS)
    await page.screenshot({
      path: "../../.local/sign-in-mobile.png",
      fullPage: true,
    });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
});

test("public browsing, a failed link and first sign-in preserve guest progress exactly once", async ({
  page,
  browser,
}) => {
  await page.goto("/");
  await expect(page).toHaveURL(/\/sheets$/);
  await page.getByRole("link", { name: "Two Sum", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Two Sum" })).toBeVisible();
  const practice = page.url();
  for (const path of [
    "/today",
    "/history",
    "/explore",
    "/account",
    "/sheets",
  ]) {
    const res = await page.goto(path);
    expect(res?.status()).toBe(200);
    expect(new URL(page.url()).pathname).toBe(path);
    await expect(
      page.getByRole("link", { name: "Sign in", exact: true }).first(),
    ).toBeVisible();
  }
  expect(
    (await page.context().cookies()).filter((c) =>
      c.name.startsWith("revisit"),
    ),
  ).toHaveLength(0);
  await page
    .getByRole("button", { name: "Mark solved · Two Sum", exact: true })
    .click();
  await expect(page.getByRole("status")).toContainText("Next review");
  const cookies = await page.context().cookies();
  expect(cookies.find((c) => c.name === "revisit_test_guest")?.httpOnly).toBe(
    true,
  );
  expect(cookies.some((c) => c.name === "revisit_test")).toBe(false);
  await page.goto(practice);
  await page.getByRole("textbox").fill("Private guest note");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(page.getByText("Note saved", { exact: true })).toBeVisible();
  await page.reload();
  await expect(page.getByRole("textbox")).toHaveValue("Private guest note");
  const scheduled = page.locator("#response time");
  const date = await scheduled.getAttribute("datetime");
  expect(date).toBeTruthy();
  await page.goto("/today");
  await expect(page.getByText("Reviews up to date")).toBeVisible();
  await page.goto("/account");
  await expect(page.getByRole("button", { name: "Sign out" })).toHaveCount(0);
  await page.getByLabel("Daily goal").selectOption("5");
  await page.getByRole("button", { name: "Save plan" }).click();
  await expect(page).toHaveURL(/\/today$/);
  await page.goto("/account");
  await expect(page.getByLabel("Daily goal")).toHaveValue("5");
  const stranger = await browser.newPage({ javaScriptEnabled: false });
  await stranger.goto(practice);
  await expect(stranger.getByRole("textbox")).toHaveValue("");
  await stranger.goto("/history");
  await expect(stranger.getByText("No practice recorded yet")).toBeVisible();
  await stranger.close();
  await page.goto("/auth/callback?code=fake");
  await expect(page.getByRole("alert")).toContainText("different browser");
  await page.goto(practice);
  await expect(page.getByRole("textbox")).toHaveValue("Private guest note");
  const email = randomUUID() + "@example.com";
  await signIn(page, email, "/history");
  await expect(page.getByText("Two Sum", { exact: true })).toHaveCount(1);
  await page.goto("/today");
  await expect(page.getByText("Reviews up to date")).toBeVisible();
  await page.goto(practice);
  await expect(scheduled).toHaveAttribute("datetime", date!);
  await expect(page.getByRole("textbox")).toHaveValue("Private guest note");
  await page.goto("/account");
  await expect(page.getByLabel("Daily goal")).toHaveValue("5");
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page).toHaveURL(/\/sheets$/);
  await page.goto(practice);
  await expect(page.getByRole("textbox")).toHaveValue("");
  // A copied guest cookie cannot recover the notes or duplicate the import.
  await page.context().addCookies(cookies);
  await page.goto("/history");
  await expect(page.getByText("No practice recorded yet")).toBeVisible();
  await page.context().addCookies(cookies);
  await signIn(page, email, "/history");
  await expect(page.getByText("Two Sum", { exact: true })).toHaveCount(1);
});
