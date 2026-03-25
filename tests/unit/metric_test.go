package unit

import (
	"database/sql"
	"encoding/json"
	"testing"
	"github.com/onsi/ginkgo"
	"github.com/onsi/gomega"
	"apex-monitor/src/models"
	"apex-monitor/src/utils"
)

var _ = ginkgo.Describe("Metric model tests", func() {
	ginkgo.It("Should create a new metric", func() {
		metric := models.Metric{
			Name:  "Test Metric",
			Value: 10,
		}
		jsonMetric, err := json.Marshal(metric)
		gomega.Expect(err).Should(gomega.BeNil())
		gomega.Expect(jsonMetric).ShouldNot(gomega.BeNil())
	})
	ginkgo.It("Should validate metric fields", func() {
		metric := models.Metric{
			Name:  "Test Metric",
			Value: 10,
		}
		gomega.Expect(metric.Validate()).Should(gomega.BeNil())
		metric.Name = ""
		gomega.Expect(metric.Validate()).ShouldNot(gomega.BeNil())
	})
})
