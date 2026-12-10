package wheelsetlacing

import (
	"math"
	"testing"
)

func TestCalculateWheelsetLacingAngularLayoutCoversRegisteredTopologySpokes(t *testing.T) {
	for _, topologyID := range []string{
		"16h-symmetric-1to1-1x",
		"24h-symmetric-1to1-2x",
		"24h-uniform-2to1",
		"18h-uniform-2to1",
		"21h-g3-2to1",
	} {
		t.Run(topologyID, func(t *testing.T) {
			topology, err := NewDefaultCatalog().Get(topologyID)
			if err != nil {
				t.Fatal(err)
			}
			request := WheelsetLacingAngularLayoutRequest{TopologyID: topologyID}
			if topologyID == "21h-g3-2to1" {
				request.G3RimHoleCircleRadiusMM = 232
				request.G3SideAFlangeHoleCircleRadiusMM = 66
			}
			layout, err := CalculateWheelsetLacingAngularLayout(
				request,
				topology,
			)
			if err != nil {
				t.Fatal(err)
			}
			if len(layout.Spokes) != topology.HoleCount {
				t.Fatalf("spoke count = %d, want %d", len(layout.Spokes), topology.HoleCount)
			}
			for _, spoke := range layout.Spokes {
				if !isFiniteAngularLayoutValue(spoke.RelativeAngleRadians) {
					t.Fatalf("spoke %d has non-finite relative angle %v", spoke.ID, spoke.RelativeAngleRadians)
				}
				if math.Abs(spoke.RelativeAngleRadians) > math.Pi {
					t.Fatalf("spoke %d relative angle %v is outside normalized range", spoke.ID, spoke.RelativeAngleRadians)
				}
			}
		})
	}
}

func TestCalculateWheelsetLacingAngularLayoutBalancesJbendUniformTwoToOneWithoutChangingOtherLayouts(t *testing.T) {
	catalog := NewDefaultCatalog()
	eighteenHoleJBendTopology, err := catalog.Get("18h-uniform-2to1")
	if err != nil {
		t.Fatal(err)
	}
	eighteenHoleJBendLayout, err := CalculateWheelsetLacingAngularLayout(
		WheelsetLacingAngularLayoutRequest{TopologyID: eighteenHoleJBendTopology.ID},
		eighteenHoleJBendTopology,
	)
	if err != nil {
		t.Fatal(err)
	}
	driveSpokeCount := 0
	for _, spoke := range eighteenHoleJBendLayout.Spokes {
		if spoke.Side != SideA {
			continue
		}
		driveSpokeCount++
		wantRelativeAngle := 55 * math.Pi / 180
		if spoke.Type == SpokeTypeTrailing {
			wantRelativeAngle = -wantRelativeAngle
		}
		if math.Abs(spoke.RelativeAngleRadians-wantRelativeAngle) > 1e-9 {
			t.Fatalf("18H J-bend drive spoke %d relative angle = %v radians, want %v", spoke.ID, spoke.RelativeAngleRadians, wantRelativeAngle)
		}
	}
	if driveSpokeCount != 12 {
		t.Fatalf("18H J-bend drive spoke count = %d, want 12", driveSpokeCount)
	}

	for _, driveSideHole := range eighteenHoleJBendLayout.HubHolesA {
		nearestNonDriveHolePhaseDifference := math.Pi
		for _, nonDriveSideHole := range eighteenHoleJBendLayout.HubHolesB {
			phaseDifference := math.Abs(normalizeWheelsetLacingAngularDifference(
				driveSideHole.AngleRadians - nonDriveSideHole.AngleRadians,
			))
			if phaseDifference < nearestNonDriveHolePhaseDifference {
				nearestNonDriveHolePhaseDifference = phaseDifference
			}
		}
		if math.Abs(nearestNonDriveHolePhaseDifference-math.Pi/12) > 1e-9 {
			t.Fatalf("18H J-bend drive flange hole %d is %v radians from the nearest non-drive hole, want a half-pitch separation", driveSideHole.ID, nearestNonDriveHolePhaseDifference)
		}
	}

	twentyFourHoleJBendTopology, err := catalog.Get("24h-uniform-2to1")
	if err != nil {
		t.Fatal(err)
	}
	twentyFourHoleJBendLayout, err := CalculateWheelsetLacingAngularLayout(
		WheelsetLacingAngularLayoutRequest{TopologyID: twentyFourHoleJBendTopology.ID},
		twentyFourHoleJBendTopology,
	)
	if err != nil {
		t.Fatal(err)
	}
	driveSpokeCount = 0
	for _, spoke := range twentyFourHoleJBendLayout.Spokes {
		if spoke.Side != SideA {
			continue
		}
		driveSpokeCount++
		wantRelativeAngle := 41.25 * math.Pi / 180
		if spoke.Type == SpokeTypeTrailing {
			wantRelativeAngle = -wantRelativeAngle
		}
		if math.Abs(spoke.RelativeAngleRadians-wantRelativeAngle) > 1e-9 {
			t.Fatalf("24H J-bend drive spoke %d relative angle = %v radians, want %v", spoke.ID, spoke.RelativeAngleRadians, wantRelativeAngle)
		}
	}
	if driveSpokeCount != 16 {
		t.Fatalf("24H J-bend drive spoke count = %d, want 16", driveSpokeCount)
	}

	twentyFourHoleSymmetricJBendTopology, err := catalog.Get("24h-symmetric-1to1-2x")
	if err != nil {
		t.Fatal(err)
	}
	twentyFourHoleSymmetricJBendLayout, err := CalculateWheelsetLacingAngularLayout(
		WheelsetLacingAngularLayoutRequest{TopologyID: twentyFourHoleSymmetricJBendTopology.ID},
		twentyFourHoleSymmetricJBendTopology,
	)
	if err != nil {
		t.Fatal(err)
	}
	for index, driveSideHole := range twentyFourHoleSymmetricJBendLayout.HubHolesA {
		wantAngle := float64(index)*2*math.Pi/12 - math.Pi/2 + math.Pi/24
		if math.Abs(normalizeWheelsetLacingAngularDifference(driveSideHole.AngleRadians-wantAngle)) > 1e-9 {
			t.Fatalf("24H 1:1 J-bend drive flange hole %d angle changed to %v radians, want %v", driveSideHole.ID, driveSideHole.AngleRadians, wantAngle)
		}
	}

	eighteenHoleStraightPullTopology, err := catalog.Get("18h-uniform-2to1-straight-pull")
	if err != nil {
		t.Fatal(err)
	}
	eighteenHoleStraightPullLayout, err := CalculateWheelsetLacingAngularLayout(
		WheelsetLacingAngularLayoutRequest{TopologyID: eighteenHoleStraightPullTopology.ID},
		eighteenHoleStraightPullTopology,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(eighteenHoleStraightPullLayout.HubHolesA) != 6 {
		t.Fatalf("18H straight-pull drive flange has %d holes, want 6 paired anchors", len(eighteenHoleStraightPullLayout.HubHolesA))
	}
}

func TestCalculateWheelsetLacingAngularLayoutG3SpacingDefaultsAndCustomClosure(t *testing.T) {
	topology, err := NewDefaultCatalog().Get("21h-g3-2to1")
	if err != nil {
		t.Fatal(err)
	}

	defaultLayout, err := CalculateWheelsetLacingAngularLayout(
		WheelsetLacingAngularLayoutRequest{
			TopologyID: topology.ID, G3RimHoleCircleRadiusMM: 232, G3SideAFlangeHoleCircleRadiusMM: 66,
		},
		topology,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !defaultLayout.G3Spacing.Enabled || defaultLayout.G3Spacing.GroupCount != 7 {
		t.Fatalf("unexpected default G3 spacing: %+v", defaultLayout.G3Spacing)
	}

	customLayout, err := CalculateWheelsetLacingAngularLayout(
		WheelsetLacingAngularLayoutRequest{
			TopologyID:                           topology.ID,
			G3RimHoleSpacingAToBDegrees:          2.5,
			G3RimHoleSpacingBToADegrees:          8.5,
			G3RimHoleSpacingAToNextGroupADegrees: 40.4285714286,
		},
		topology,
	)
	if err != nil {
		t.Fatal(err)
	}
	if customLayout.G3Spacing.SpacingAToBDegrees != 2.5 || customLayout.G3Spacing.SpacingBToADegrees != 8.5 {
		t.Fatalf("unexpected custom G3 spacing: %+v", customLayout.G3Spacing)
	}
	if defaultLayout.Spokes[7].RelativeAngleRadians == customLayout.Spokes[7].RelativeAngleRadians {
		t.Fatal("custom G3 spacing must change the mapped spoke phase")
	}
}

func isFiniteAngularLayoutValue(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
