from unittest.mock import patch

import pytest

from app.models import Workload
from app.services.policy_runner import validate_workload


@pytest.mark.parametrize("replicas, public, expected", [
    (10, False, set()),
    (11, False, {"restrict-expensive-capacity"}),
    (10, True, {"deny-public-ip-unapproved"}),
    (11, True, {"restrict-expensive-capacity", "deny-public-ip-unapproved"}),
])
def test_production_review_boundaries(replicas, public, expected):
    workload = Workload(
        name="policy-example", owner="platform", environment="prod",
        cost_center="engineering", cpu_limit="500m", memory_limit="512Mi",
        replicas=replicas, public_access=public, data_classification="internal",
    )
    with patch("app.services.policy_runner.run_command", return_value={"exit_code": 0}):
        result = validate_workload(workload)
    assert {item["policy"] for item in result["violations"]} == expected
    assert result["status"] == ("failed" if expected else "passed")
