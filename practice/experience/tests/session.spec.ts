import { test, expect } from "@playwright/test";

test("native forms keep the sheet and filters after saving a note and a result", async ({
  browser,
}) => {
  const page = await browser.newPage({ javaScriptEnabled: false });
  await page.goto("/sheets?sheet=revision&topic=Arrays");
  const link = page.getByRole("link", { name: "Two Sum", exact: true }).first();
  const from = new URL(
    (await link.getAttribute("href"))!,
    page.url(),
  ).searchParams.get("from");
  expect(from).toContain("topic=Arrays");
  await link.click();
  await page.getByRole("textbox").fill("Check complements");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(page.getByText("Note saved", { exact: true })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Sheets", exact: true }).last(),
  ).toHaveAttribute("href", from!);
  await page.getByRole("button", { name: /^Solved/ }).click();
  await expect(
    page.getByRole("link", { name: "Back to sheet" }),
  ).toHaveAttribute("href", from!);
  await page.close();
});

test("practice, save a private note, return to a shorter queue, then read a chapter", async ({
  page,
}) => {
  await page.goto("/today");
  await expect(
    page.getByRole("heading", { name: "Today’s practice" }),
  ).toBeVisible();
  await expect(page.locator(".item")).toHaveCount(3);
  await page.getByRole("link", { name: "Start session" }).click();
  await expect(page.getByRole("heading", { name: "Two Sum" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Open on LeetCode" }),
  ).toHaveAttribute("href", "https://leetcode.com/problems/two-sum");
  await expect(page.getByText("Review schedule", { exact: true })).toHaveCount(
    0,
  );
  await page.getByRole("textbox").fill("Use a map for the complement.");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(page.getByText("Note saved")).toBeVisible();
  await page.reload();
  await expect(page.getByRole("textbox")).toHaveValue(
    "Use a map for the complement.",
  );
  await page.getByRole("button", { name: /Solved/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  const scheduled = page.locator("#response time");
  const next = await scheduled.getAttribute("datetime");
  expect(next).toMatch(/^\d{4}-\d{2}-\d{2}$/);
  await page.reload();
  await expect(scheduled).toHaveAttribute("datetime", next!);
  await page.getByRole("link", { name: "Back to Today" }).click();
  await expect(page.getByText("Reviews up to date")).toBeVisible();
  await expect(page.getByText("Two Sum", { exact: true })).toHaveCount(0);
  await expect(page.getByText("Upcoming reviews")).toHaveCount(0);
  await expect(page.locator(".item")).toHaveCount(2);
  await expect(page.getByText("1 / 3")).toBeVisible();
  await page.getByRole("link", { name: /Scale from Zero/ }).click();
  await expect(page.locator("article h2").first()).toContainText(
    "Introduction",
  );
  const figure = page.locator("article img").first();
  await figure.scrollIntoViewIfNeeded();
  await expect
    .poll(() =>
      figure.evaluate((img) => (img as HTMLImageElement).naturalWidth),
    )
    .toBeGreaterThan(0);
  await page.getByRole("button", { name: /Studied/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await page.getByRole("link", { name: "History", exact: true }).click();
  await expect(page.getByText("Two Sum")).toBeVisible();
  await expect(page.getByText("Studied", { exact: true })).toBeVisible();
});

test("change the daily mix and search all data on a phone", async ({
  page,
}) => {
  await page.setViewportSize({ width: 360, height: 780 });
  await page.goto("/today");
  await page.getByRole("link", { name: "Edit plan" }).click();
  await page.getByLabel("Practice track").selectOption("coding");
  await page.getByLabel("Coding topic").selectOption("Array");
  await page.getByLabel("Difficulty").selectOption("Easy");
  await page.getByLabel("Daily goal").selectOption("2");
  await page.getByRole("button", { name: "Save plan" }).click();
  await expect(page.locator(".item")).toHaveCount(2);
  await expect(page.locator(".item .Easy")).toHaveCount(2);
  await page.getByRole("link", { name: "Explore", exact: true }).click();
  await expect(page.getByText("3,792 exercises")).toBeVisible();
  await page.getByLabel("Search titles").fill("Two Sum");
  await page.getByLabel("Company CSV").selectOption("amazon");
  await page.getByRole("button", { name: "Search" }).click();
  await expect(page.locator(".item").first()).toContainText("Two Sum");
  await page.getByRole("link", { name: "System design", exact: true }).click();
  await expect(page.locator(".item")).toHaveCount(16);
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
});

test("server rendered forms also work without JavaScript", async ({
  browser,
}) => {
  const page = await browser.newPage({ javaScriptEnabled: false });
  await page.goto("/today");
  await page.getByRole("link", { name: "Start session" }).click();
  await page.getByRole("button", { name: /Tried/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await page.close();
});

test("two tabs compare a stale note before replacing it", async ({
  page,
  context,
}) => {
  await page.goto("/today");
  await page.getByRole("link", { name: "Start session" }).click();
  await expect(page.getByRole("textbox")).toBeVisible();
  const other = await context.newPage();
  await other.goto(page.url());
  await other.getByRole("textbox").fill("Second tab draft");
  await page.getByRole("textbox").fill("First tab note");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(page.getByText("Note saved")).toBeVisible();
  await other.getByRole("button", { name: "Save note" }).click();
  await expect(
    other.getByText("First tab note", { exact: true }),
  ).toBeVisible();
  await expect(other.getByRole("textbox")).toHaveValue("Second tab draft");
  await other.getByRole("button", { name: "Replace saved note" }).click();
  await expect(other.getByText("Note saved")).toBeVisible();
  await other.reload();
  await expect(other.getByRole("textbox")).toHaveValue("Second tab draft");
});
