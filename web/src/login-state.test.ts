import { test } from "node:test";
import assert from "node:assert/strict";
import { loginNotice } from "./login-state.ts";

test("login reasons distinguish legacy expiry, invalid access, missing data and explicit logout", () => {
  assert.match(loginNotice("expired", "signed-in").message, /30 天/);
  assert.match(loginNotice("invalid", "signed-in").message, /撤销/);
  assert.match(loginNotice("missing", "signed-in").message, /信息已丢失/);
  assert.match(loginNotice("missing", "signed-out").title, /已退出/);
  assert.match(loginNotice("missing", "").message, /尚未登录/);
  assert.doesNotMatch(loginNotice("missing", "").message, /过期|到期|撤销/);
  assert.match(loginNotice(undefined, "signed-in").title, /重新登录/);
});
