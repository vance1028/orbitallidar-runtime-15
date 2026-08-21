package airspace

func CloneLaserRangerCalibration(value LaserRangerCalibration) LaserRangerCalibration {
	clone := value
	clone.StationClasses = append([]string(nil), value.StationClasses...)
	clone.Labels = make(map[string]string, len(value.Labels))
	for key, item := range value.Labels {
		clone.Labels[key] = item
	}
	return clone
}

func ClonePassWindow(value PassWindow) PassWindow {
	clone := value
	clone.StationIDs = append([]string(nil), value.StationIDs...)
	return clone
}

func CloneStations(values []Station) []Station {
	return append([]Station(nil), values...)
}

func RestoreLabels(snapshot map[string]string) map[string]string {
	labels := make(map[string]string, len(snapshot))
	for key, value := range snapshot {
		labels[key] = value
	}
	return labels
}
