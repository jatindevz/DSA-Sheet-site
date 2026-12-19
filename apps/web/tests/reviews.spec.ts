import { test, expect, type Page } from "@playwright/test";

async function setZone(page: Page, zone: string, daily = "1") {
  await page.goto("/account");
  await page.getByLabel("Time zone").selectOption(zone);
  await page.getByLabel("Daily goal").selectOption(daily);
  await page.getByRole("button", { name: "Save plan" }).click();
  await expect(page).toHaveURL(/\/today$/);
}

test("recommendations skip scheduled work and reviews take priority until caught up", async ({
  page,
}) => {
  test.setTimeout(210000);
  const main = page.getByRole("navigation", { name: "Main" });
  const links = page
    .getByRole("region", { name: "Recommended next" })
    .getByRole("link");
  const shot = async (name: string) => {
    if (process.env.REVIEW_SHOTS) {
      await page.evaluate(() => document.fonts.ready);
      await page.screenshot({
        path: "../../.local/review-" + name + ".png",
        fullPage: true,
      });
    }
  };
  // A retry is due tomorrow. These two time zones are 25 hours apart,
  // so the test crosses a local day without moving the server clock.
  await setZone(page, "Pacific/Pago_Pago");
  await page.getByRole("link", { name: "Start session" }).click();
  await expect(links).toHaveCount(3);
  const original = new URL(page.url()).pathname;
  const destinations = await links.evaluateAll((nodes) =>
    nodes.map((n) => new URL((n as HTMLAnchorElement).href).pathname),
  );
  expect(new Set([...destinations, original]).size).toBe(4);
  await shot("problem");
  await page.getByRole("button", { name: /Tried/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await expect(page.locator("#response")).toContainText("Your next attempt");
  await expect(page.locator("#response time")).toBeVisible();
  await links.first().click();
  await expect(page).toHaveURL(new RegExp(destinations[0]));
  await expect(links).toHaveCount(3);
  expect(
    await links.evaluateAll((nodes) =>
      nodes.map((n) => new URL((n as HTMLAnchorElement).href).pathname),
    ),
  ).not.toContain(original);
  await page.getByRole("button", { name: /Tried/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await page.goto("/");
  await expect(page).toHaveURL(/\/today$/);
  await expect(page.getByText("Nice work today.")).toBeVisible();
  await expect(page.locator(".session .item, .session .entry")).toHaveCount(0);
  await setZone(page, "Pacific/Kiritimati");
  await expect(
    page.getByRole("heading", { name: /Due reviews/ }),
  ).toBeVisible();
  await expect(main.locator('a[href="/today"] .due')).toHaveText("2");
  await page.goto("/");
  await expect(page).toHaveURL(/\/today$/);
  await expect(
    main.getByRole("link", { name: "Reviews", exact: true }),
  ).toHaveCount(0);
  const visible = page.locator(".session .item:visible");
  await expect(visible).toHaveCount(1);
  await expect(
    page.getByText("View remaining 1 review", { exact: true }),
  ).toBeVisible();
  await shot("due");
  const start = page.getByRole("link", { name: "Start review", exact: true });
  const first = await start.getAttribute("href");
  await main.getByText("Sheets", { exact: true }).click();
  await expect(start).toHaveAttribute("href", first!);
  await shot("sheets");
  await page.setViewportSize({ width: 360, height: 810 });
  await shot("mobile-sheets");
  await start.click();
  await expect(main.locator('[aria-current="page"]')).toContainText("Today");
  await expect(links).toHaveCount(3);
  await expect(page.getByRole("button", { name: /Solved/ })).toBeVisible();
  await shot("mobile-problem");
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("button", { name: /Solved/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await expect(main.locator('a[href="/today"] .due')).toHaveText("1");
  const next = page.getByRole("link", { name: "Next review" });
  await expect(next).toBeVisible();
  const expectedNext = await next.getAttribute("href");
  expect(expectedNext).not.toBe(first);
  // Once the goal is met every outstanding review is optional.
  await main.getByRole("link", { name: /^Today/ }).click();
  await expect(page.getByText(/Daily goal reached/)).toBeVisible();
  await expect(visible).toHaveCount(0);
  await expect(
    page.getByRole("link", { name: "Review one more" }),
  ).toHaveAttribute("href", expectedNext!);
  await page.getByText("View remaining 1 review", { exact: true }).click();
  await expect(visible).toHaveCount(1);
  await visible.click();
  await page.getByRole("button", { name: /Solved/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await expect(main.locator('a[href="/today"] .due')).toHaveCount(0);
  await page.getByRole("link", { name: "Back to Today" }).click();
  await expect(page.getByText("Nice work today.")).toBeVisible();
  await expect(page.locator(".session .item, .session .entry")).toHaveCount(0);
  await page.goto("/");
  await expect(page).toHaveURL(/\/today$/);
});

test("Today shows reviews before new practice, then hands off to the first planned exercise", async ({
  page,
}) => {
  test.setTimeout(150000);
  await setZone(page, "Pacific/Pago_Pago", "3");
  await page.getByRole("link", { name: "Start session" }).click();
  await page.getByRole("button", { name: /Tried/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await setZone(page, "Pacific/Kiritimati", "3");
  await page.goto("/reviews");
  await expect(page).toHaveURL(/\/today$/);
  const due = page.getByRole("region", { name: /Due reviews/ });
  const fresh = page.getByRole("region", { name: /New practice/ });
  await expect(due.locator(".item")).toHaveCount(1);
  await expect(due.locator(".item")).toContainText("Two Sum");
  await expect(fresh.locator(".item")).toHaveCount(2);
  await expect(page.locator(".backlog")).toHaveCount(0);
  await expect(page.locator(".session section h2")).toHaveText([
    /Due reviews/,
    /New practice/,
  ]);
  const target = await fresh.locator(".item").first().getAttribute("href");
  const capture = async (name: string) => {
    if (process.env.REVIEW_SHOTS) {
      await page.evaluate(() => document.fonts.ready);
      await page.screenshot({
        path: "../../.local/unified-" + name + ".png",
        fullPage: true,
      });
    }
  };
  await capture("today");
  await page.setViewportSize({ width: 360, height: 800 });
  await capture("mobile");
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("link", { name: "Start review" }).click();
  await page.getByRole("button", { name: /Solved/ }).click();
  const start = page.getByRole("link", { name: "Start new practice" });
  await expect(start).toHaveAttribute("href", target!);
  await start.click();
  await expect(page).toHaveURL(new RegExp(target!));
  await page.getByRole("link", { name: "Today", exact: true }).last().click();
  await expect(due).toHaveCount(0);
  await expect(fresh.locator(".item")).toHaveCount(2);
  await expect(page.getByText("Reviews up to date")).toBeVisible();
  await expect(page.getByText("Two Sum", { exact: true })).toHaveCount(0);
  await capture("caught");
  await page.getByText("How reviews work").click();
  await expect(page.getByLabel("Review intervals in days")).toBeVisible();
});

async function seedReviews(page: Page, count: number, goal: string) {
  await setZone(page, "Pacific/Pago_Pago", goal);
  // Use real exercise links and form receipts from this isolated browser.
  const submissions = [];
  for (const n of [1, 2]) {
    await page.goto("/sheets?sheet=revision&topic=*&page=" + n);
    submissions.push(
      ...(await page.locator(".problem form").evaluateAll((forms) =>
        forms.map((form) => {
          const data = new FormData(form as HTMLFormElement);
          return {
            id: String(data.get("id")),
            request: String(data.get("request")),
          };
        }),
      )),
    );
  }
  expect(submissions.length).toBeGreaterThanOrEqual(count + 1);
  for (const [i, row] of submissions.slice(0, count + 1).entries()) {
    const result = await page.request.post("/practice/" + row.id + "?/record", {
      headers: {
        origin: new URL(page.url()).origin,
        accept: "application/json",
        "x-sveltekit-action": "true",
      },
      form: {
        request: row.request,
        version: 0,
        outcome: i === count ? "solved" : "tried",
      },
    });
    expect((await result.json()).type).toBe("success");
  }
  // Leave one future item in the schedule to check it never enters the backlog.
  await setZone(page, "Pacific/Kiritimati", goal);
}

test("a goal of three keeps seventeen of twenty reviews optional as the plan is completed", async ({
  page,
  browser,
}) => {
  test.setTimeout(210000);
  await seedReviews(page, 20, "3");
  await page.goto("/sheets");
  await page.waitForLoadState("networkidle");
  await page.locator('header nav a[href="/today"]').click();
  const visible = page.locator(".session .item:visible");
  const more = page.getByText("View remaining 17 reviews", { exact: true });
  const summary = page.locator(".backlog summary");
  await expect(visible).toHaveCount(3);
  await expect(more).toBeVisible();
  await expect(page.locator(".backlog .item")).toHaveCount(0);
  await expect(page.locator("#new-practice")).toHaveCount(0);
  await expect(page.locator("#due .count")).toHaveText("3");
  await expect(page.locator('nav a[href="/today"] .due')).toHaveText("20");
  await expect(
    page.getByRole("link", { name: "Start review" }),
  ).toHaveAttribute("href", (await visible.first().getAttribute("href"))!);
  const firstThree = await visible.locator("h3").allTextContents();
  if (process.env.REVIEW_SHOTS) {
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({
      path: "../../.local/backlog-today.png",
      fullPage: true,
    });
  }
  await summary.press("Enter");
  await expect(page.getByText("Hide remaining 17 reviews")).toBeVisible();
  await expect(visible).toHaveCount(20);
  const all = await visible.locator("h3").allTextContents();
  expect(new Set(all).size).toBe(20);
  expect(all.slice(0, 3)).toEqual(firstThree);
  await summary.press("Space");
  await expect(visible).toHaveCount(3);

  const phone = await browser.newPage({
    storageState: await page.context().storageState(),
    javaScriptEnabled: false,
    viewport: { width: 360, height: 800 },
  });
  await phone.goto("/today");
  await expect(phone.locator(".session .item:visible")).toHaveCount(3);
  if (process.env.REVIEW_SHOTS) {
    await phone.evaluate(() => document.fonts.ready);
    await phone.screenshot({
      path: "../../.local/backlog-mobile.png",
      fullPage: true,
    });
  }
  await phone.getByText("View remaining 17 reviews").click();
  await expect(phone.locator(".session .item:visible")).toHaveCount(20);
  expect(
    await phone.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await phone.close();

  for (let completed = 1; completed <= 3; completed++) {
    await visible.first().click();
    await page.getByRole("button", { name: /Solved/ }).click();
    await expect(page.getByText("Result saved")).toBeVisible();
    await page.goto("/today");
    await expect(visible).toHaveCount(3 - completed);
    await expect(more).toBeVisible();
    await expect(page.locator("#new-practice")).toHaveCount(0);
    expect(await visible.locator("h3").allTextContents()).toEqual(
      firstThree.slice(completed),
    );
  }
  await expect(page.getByText("Daily goal reached")).toBeVisible();
  await more.click();
  await expect(visible).toHaveCount(17);
  expect(await visible.locator("h3").allTextContents()).toEqual(all.slice(3));
});

test("a long backlog stays accessible from Today and old paginated links", async ({
  page,
}) => {
  test.setTimeout(150000);
  await seedReviews(page, 26, "1");
  const visible = page.locator(".session .item:visible");
  const extras = page.locator(".backlog .item:visible");
  await expect(page.locator("#due .count")).toHaveText("1");
  await expect(visible).toHaveCount(1);
  await expect(page.getByRole("navigation", { name: "Pages" })).toHaveCount(0);
  await page.getByText("View remaining 25 reviews").click();
  await expect(visible).toHaveCount(25);
  const firstPage = await visible.locator("h3").allTextContents();
  await page
    .getByRole("navigation", { name: "Pages" })
    .getByRole("link", { name: /Next/ })
    .click();
  await expect(page).toHaveURL(/today[?]page=2/);
  await expect(extras).toHaveCount(1);
  await expect(page.locator(".session .entry")).toHaveCount(0);
  await expect(page.getByText("Upcoming reviews")).toHaveCount(0);
  await page.goto("/reviews?page=2");
  await expect(page).toHaveURL(/today[?]page=2/);
  await expect(extras).toHaveCount(1);
  await page
    .getByRole("navigation", { name: "Pages" })
    .getByRole("link", { name: /Previous/ })
    .click();
  await expect(visible).toHaveCount(25);
  expect(await visible.locator("h3").allTextContents()).toEqual(firstPage);
  await page.goto("/today?page=2");
  expect(firstPage).not.toContain(await extras.locator("h3").textContent());
  await extras.click();
  await page.getByRole("button", { name: /Solved/ }).click();
  await expect(page.getByText("Result saved")).toBeVisible();
  await page.goto("/reviews?page=2");
  await expect(page).toHaveURL(/\/today$/);
  await expect(visible).toHaveCount(0);
  await page.getByText("View remaining 25 reviews").click();
  await expect(visible).toHaveCount(25);
  await expect(page.getByRole("navigation", { name: "Pages" })).toHaveCount(0);
});
