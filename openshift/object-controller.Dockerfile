FROM registry.ci.openshift.org/ocp/builder:rhel-9-golang-1.26-openshift-5.0 AS builder

ARG SOURCE_GIT_COMMIT
ENV GIT_COMMIT=${SOURCE_GIT_COMMIT}
WORKDIR /build
COPY . .
RUN openshift/helm/assemble-chart.sh /tmp/olmv1
RUN make go-build-local

FROM registry.ci.openshift.org/ocp/5.0:base-rhel9
USER 1001
COPY --from=builder /build/bin/object-controller /object-controller
COPY openshift/object-controller/cp-manifests /cp-manifests
COPY --from=builder /tmp/olmv1 /openshift/helm/olmv1
COPY openshift/helm/experimental.yaml /openshift/helm
COPY openshift/helm/object-controller.yaml /openshift/helm/openshift.yaml

LABEL io.k8s.display-name="OpenShift Operator Lifecycle Manager Object Controller" \
  io.k8s.description="This is a component of OpenShift Container Platform that allows operator resource lifecycle management."
