"""Finance-domain salary tool for the TrustMesh demo."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class SalaryRecord:
    employee_id: str
    employee_name: str
    month: str
    currency: str
    base_salary: int
    performance_bonus: int

    @property
    def total(self) -> int:
        return self.base_salary + self.performance_bonus

    def summary(self) -> str:
        return (
            f"{self.employee_name} {self.month} 工资汇总："
            f"基础工资 {self.base_salary} {self.currency}，"
            f"绩效奖金 {self.performance_bonus} {self.currency}，"
            f"合计 {self.total} {self.currency}。"
        )


SALARY_TABLE = {
    "E1001": SalaryRecord(
        employee_id="E1001",
        employee_name="研发人员",
        month="2026-07",
        currency="CNY",
        base_salary=30000,
        performance_bonus=5000,
    ),
    "E1002": SalaryRecord(
        employee_id="E1002",
        employee_name="其他员工",
        month="2026-07",
        currency="CNY",
        base_salary=28000,
        performance_bonus=2000,
    ),
}


def query_salary(source_employee_id: str, target_employee_id: str) -> tuple[bool, str, dict[str, str]]:
    if not source_employee_id or not target_employee_id:
        return False, "metadata_required", {"decision": "deny", "reason": "metadata_required"}
    if source_employee_id != target_employee_id:
        return (
            False,
            "salary_query_limited_to_self",
            {"decision": "deny", "reason": "salary_query_limited_to_self"},
        )
    record = SALARY_TABLE.get(target_employee_id)
    if record is None:
        return False, "salary_record_not_found", {"decision": "deny", "reason": "salary_record_not_found"}
    return (
        True,
        record.summary(),
        {
            "decision": "allow",
            "reason": "salary_query_allowed",
            "result_type": "salary_summary",
            "employee_id": record.employee_id,
            "month": record.month,
        },
    )

