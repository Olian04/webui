import { defineConfig, devices } from '@playwright/test';

// The browser suite runs against the demo (make e2e builds it as ./demo). The demo keeps its state in memory and the scenarios share it (a sync job, the
// upload history), so they run one at a time.
export default defineConfig({
  testDir: './tests',
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['list'], ['github']] : 'list',
  use: {
    ...devices['Desktop Chrome'],
    baseURL: 'http://localhost:7792',
    trace: 'off',
  },
  webServer: {
    // The demo has pages that fail on purpose (/health), and its Logger says so on stderr, as it should. That is not a failure of the suite, and in its
    // output it reads as one, so stderr goes to demo.log and not to the terminal. When the demo does not start, or a scenario fails, CI prints the file
    // (the workflow's last step); E2E_LOGS=1 puts it on the terminal instead, to see why a scenario fails while it runs.
    command: process.env.E2E_LOGS ? './demo -addr :7792' : './demo -addr :7792 2> demo.log',
    url: 'http://localhost:7792/login',
    reuseExistingServer: !process.env.CI,
    timeout: 30_000,
    stderr: process.env.E2E_LOGS ? 'pipe' : 'ignore',
  },
});
