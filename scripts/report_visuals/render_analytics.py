#!/usr/bin/env python3
"""
Read ReportAnalytics JSON from stdin; write chart PNGs as base64 JSON to stdout.
Uses pandas + numpy + matplotlib for stable colour bar/line/pie charts.
"""

from __future__ import annotations

import base64
import io
import json
import sys
from typing import Any

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402
import numpy as np  # noqa: E402
import pandas as pd  # noqa: E402

# Brand palette (matches sri-renuka-dairy-web chart-colors.ts)
COLORS = {
    "milk": "#00B2A9",
    "sales": "#2D7FF9",
    "expense": "#E85D4C",
    "feed": "#F5A623",
    "medical": "#9B59B6",
    "supply": "#6B5CE7",
    "maintenance": "#63666A",
    "buffalo": "#00786C",
    "cattle": "#4A90D9",
    "other": "#94A3B8",
}

CATEGORY_COLORS = {
    "FEED": COLORS["feed"],
    "MEDICAL": COLORS["medical"],
    "SUPPLY": COLORS["supply"],
    "MAINTENANCE": COLORS["maintenance"],
    "SALARY": COLORS["cattle"],
    "SALE": COLORS["sales"],
    "PAYMENT": COLORS["milk"],
    "OTHER": COLORS["other"],
}

BILL_STATUS_COLORS = {
    "APPROVED": COLORS["milk"],
    "SUBMITTED": COLORS["sales"],
    "DRAFT": COLORS["other"],
    "RETURNED": COLORS["feed"],
    "REJECTED": COLORS["expense"],
}


def fig_to_b64(fig: plt.Figure) -> str:
    buf = io.BytesIO()
    fig.savefig(buf, format="png", dpi=120, bbox_inches="tight", facecolor="white")
    plt.close(fig)
    buf.seek(0)
    return base64.standard_b64encode(buf.read()).decode("ascii")


def parse_float(value: Any) -> float:
    if value is None:
        return 0.0
    try:
        return float(value)
    except (TypeError, ValueError):
        return 0.0


def monthly_chart(months: list[dict[str, Any]]) -> str:
    if not months:
        fig, ax = plt.subplots(figsize=(8, 4))
        ax.text(0.5, 0.5, "No monthly data", ha="center", va="center")
        ax.axis("off")
        return fig_to_b64(fig)

    df = pd.DataFrame(months)
    df["milk_litres"] = df["milk_litres"].map(parse_float)
    df["sales_inr"] = df["sales_inr"].map(parse_float)
    df["expenses_inr"] = df["expenses_inr"].map(parse_float)
    df["month_label"] = pd.to_datetime(df["month"] + "-01", errors="coerce").dt.strftime("%b %y")
    df["month_label"] = df["month_label"].fillna(df["month"])

    x = np.arange(len(df))
    width = 0.28

    fig, ax1 = plt.subplots(figsize=(10, 4.5))
    ax2 = ax1.twinx()

    ax1.bar(x - width, df["milk_litres"], width, label="Milk (L)", color=COLORS["milk"])
    ax2.bar(x, df["sales_inr"], width, label="Sales (₹)", color=COLORS["sales"], alpha=0.9)
    ax2.bar(x + width, df["expenses_inr"], width, label="Expenses (₹)", color=COLORS["expense"], alpha=0.9)

    ax1.set_ylabel("Milk (litres)", color=COLORS["milk"])
    ax2.set_ylabel("INR", color=COLORS["sales"])
    ax1.set_xticks(x)
    ax1.set_xticklabels(df["month_label"], rotation=45, ha="right")
    ax1.set_title("Monthly milk · sales · expenses")
    ax1.grid(axis="y", linestyle=":", alpha=0.4)

    lines1, labels1 = ax1.get_legend_handles_labels()
    lines2, labels2 = ax2.get_legend_handles_labels()
    ax1.legend(lines1 + lines2, labels1 + labels2, loc="upper left", fontsize=8)

    return fig_to_b64(fig)


def daily_milk_chart(points: list[dict[str, Any]]) -> str:
    if not points:
        fig, ax = plt.subplots(figsize=(8, 3))
        ax.text(0.5, 0.5, "No daily milk data", ha="center", va="center")
        ax.axis("off")
        return fig_to_b64(fig)

    df = pd.DataFrame(points)
    df["litres"] = df["litres"].map(parse_float)
    df["date"] = pd.to_datetime(df["date"], errors="coerce")
    df = df.sort_values("date")
    df["label"] = df["date"].dt.strftime("%d %b")

    fig, ax = plt.subplots(figsize=(10, 3.5))
    ax.fill_between(df["label"], df["litres"], color=COLORS["milk"], alpha=0.2)
    ax.plot(df["label"], df["litres"], color=COLORS["milk"], linewidth=2, marker="o", markersize=3)
    ax.set_title("Daily milk — last 30 days (L)")
    ax.set_ylabel("Litres")
    ax.grid(axis="y", linestyle=":", alpha=0.4)
    plt.xticks(rotation=45, ha="right", fontsize=8)

    return fig_to_b64(fig)


def expense_horizontal(categories: dict[str, Any]) -> str:
    if not categories:
        fig, ax = plt.subplots(figsize=(8, 3))
        ax.text(0.5, 0.5, "No expense categories", ha="center", va="center")
        ax.axis("off")
        return fig_to_b64(fig)

    rows = [(k, parse_float(v)) for k, v in categories.items()]
    rows = [(k, v) for k, v in rows if v > 0]
    rows.sort(key=lambda item: item[1], reverse=True)
    if not rows:
        fig, ax = plt.subplots(figsize=(8, 3))
        ax.text(0.5, 0.5, "No approved expenses", ha="center", va="center")
        ax.axis("off")
        return fig_to_b64(fig)

    df = pd.DataFrame(rows, columns=["category", "inr"])
    colors = [CATEGORY_COLORS.get(k, COLORS["other"]) for k in df["category"]]

    fig, ax = plt.subplots(figsize=(8, max(3, 0.45 * len(df))))
    y = np.arange(len(df))
    ax.barh(y, df["inr"], color=colors)
    ax.set_yticks(y)
    ax.set_yticklabels(df["category"])
    ax.invert_yaxis()
    ax.set_xlabel("INR (approved bills)")
    ax.set_title("Approved expenses by category")
    ax.grid(axis="x", linestyle=":", alpha=0.4)

    return fig_to_b64(fig)


def bills_pie(statuses: dict[str, int]) -> str:
    if not statuses or sum(statuses.values()) <= 0:
        fig, ax = plt.subplots(figsize=(5, 4))
        ax.text(0.5, 0.5, "No bills", ha="center", va="center")
        ax.axis("off")
        return fig_to_b64(fig)

    labels = list(statuses.keys())
    sizes = [statuses[k] for k in labels]
    colors = [BILL_STATUS_COLORS.get(k, COLORS["other"]) for k in labels]

    fig, ax = plt.subplots(figsize=(5, 4))
    ax.pie(sizes, labels=labels, colors=colors, autopct="%1.0f%%", startangle=90, textprops={"fontsize": 8})
    ax.set_title("Operating bills by status")

    return fig_to_b64(fig)


def milk_yield_chart(payload: dict[str, Any]) -> str:
    buckets = payload.get("buckets") or []
    period = payload.get("period") or "day"
    if not buckets:
        fig, ax = plt.subplots(figsize=(8, 3))
        ax.text(0.5, 0.5, "No milk yield data", ha="center", va="center")
        ax.axis("off")
        return fig_to_b64(fig)

    df = pd.DataFrame(buckets)
    df["litres"] = df["litres"].map(parse_float)
    labels = df["label"].astype(str)

    fig, ax = plt.subplots(figsize=(10, 3.5))
    ax.bar(labels, df["litres"], color=COLORS["milk"])
    ax.set_ylabel("Litres")
    ax.set_title(f"Milk yield ({period})")
    plt.xticks(rotation=45, ha="right", fontsize=8)
    ax.grid(axis="y", linestyle=":", alpha=0.4)

    return fig_to_b64(fig)


def main() -> int:
    try:
        raw = sys.stdin.read()
        data = json.loads(raw) if raw.strip() else {}
    except json.JSONDecodeError:
        print(json.dumps({"engine": "python", "error": "invalid_json", "charts": {}}))
        return 1

    kind = data.get("kind", "analytics")
    charts: dict[str, str] = {}

    if kind == "milk_yield":
        charts["milk_yield"] = milk_yield_chart(data.get("payload") or {})
    else:
        analytics = data.get("analytics") or data
        months = analytics.get("months") or []
        daily = analytics.get("daily_milk") or []
        expense = analytics.get("expense_by_category") or {}
        bills = analytics.get("bills_by_status") or {}

        charts["monthly_milk_sales_expense"] = monthly_chart(months)
        charts["daily_milk"] = daily_milk_chart(daily)
        charts["expense_by_category"] = expense_horizontal(expense)
        charts["bills_by_status"] = bills_pie(bills)

    print(json.dumps({"engine": "python", "charts": charts}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())