package kube

import (
	corev1 "k8s.io/api/core/v1"
)

// Pod tiene los datos de una fila de la tabla
type Pod struct {
	Nombre       string
	Estado       string
	Listos       int
	Total        int
	Reinicios    int32
	Contenedor   string // en el que se hacen logs y exec
	Contenedores []string
	Puertos      []int // los que declaran sus contenedores

	LimiteCPU     int64 // milicores; 0 si no tiene límite
	LimiteMemoria int64 // bytes
	GPUs          int64
}

func nuevoPod(p corev1.Pod) Pod {
	pod := Pod{Nombre: p.Name, Estado: string(p.Status.Phase), Total: len(p.Spec.Containers)}

	// El contenedor por defecto, o el primero si no está definido
	pod.Contenedor = p.Annotations["kubectl.kubernetes.io/default-container"]
	if pod.Contenedor == "" && len(p.Spec.Containers) > 0 {
		pod.Contenedor = p.Spec.Containers[0].Name
	}

	// Si un contenedor no tiene límite, el pod tampoco
	sinCPU, sinMemoria := false, false
	for _, c := range p.Spec.Containers {
		pod.Contenedores = append(pod.Contenedores, c.Name)
		for _, p := range c.Ports {
			pod.Puertos = append(pod.Puertos, int(p.ContainerPort))
		}

		cpu, memoria := c.Resources.Limits.Cpu(), c.Resources.Limits.Memory()
		sinCPU = sinCPU || cpu.IsZero()
		sinMemoria = sinMemoria || memoria.IsZero()
		pod.LimiteCPU += cpu.MilliValue()
		pod.LimiteMemoria += memoria.Value()

		for _, recurso := range []corev1.ResourceName{"nvidia.com/gpu", "amd.com/gpu"} {
			if gpu, ok := c.Resources.Limits[recurso]; ok {
				pod.GPUs += gpu.Value()
			}
		}
	}
	if sinCPU {
		pod.LimiteCPU = 0
	}
	if sinMemoria {
		pod.LimiteMemoria = 0
	}

	for _, c := range p.Status.ContainerStatuses {
		if c.Ready {
			pod.Listos++
		}
		pod.Reinicios += c.RestartCount
		// Muestra la causa, como CrashLoopBackOff
		if c.State.Waiting != nil {
			pod.Estado = c.State.Waiting.Reason
		}
	}
	return pod
}
