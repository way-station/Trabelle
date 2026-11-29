"use client";

import { useCallback, useState } from "react";
import { z } from "zod";

import { apiClient } from "@/lib/apiClient";
import { errorMessages } from "@/lib/messages";
import { pinSchema, type CreatePinInput, type Pin, type UpdatePinInput } from "@/domain/pins/types";

export function usePins() {
  const [pins, setPins] = useState<Pin[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const listPins = useCallback(async (planId: string): Promise<Pin[]> => {
    setLoading(true);
    setError(null);
    try {
      const result = await apiClient.get(z.array(pinSchema), `/api/v1/plans/${planId}/pins`);
      setPins(result);
      return result;
    } catch (err) {
      setError(err instanceof Error ? err.message : errorMessages.pins.fetch);
      return [];
    } finally {
      setLoading(false);
    }
  }, []);

  const createPin = useCallback(
    async (planId: string, data: CreatePinInput): Promise<Pin | null> => {
      setLoading(true);
      setError(null);
      try {
        const result = await apiClient.post(pinSchema, `/api/v1/plans/${planId}/pins`, data);
        setPins((prev) => [...prev, result]);
        return result;
      } catch (err) {
        setError(err instanceof Error ? err.message : errorMessages.pins.create);
        return null;
      } finally {
        setLoading(false);
      }
    },
    [],
  );

  const updatePin = useCallback(
    async (planId: string, pinId: string, data: UpdatePinInput): Promise<Pin | null> => {
      setLoading(true);
      setError(null);
      try {
        const result = await apiClient.patch(
          pinSchema,
          `/api/v1/plans/${planId}/pins/${pinId}`,
          data,
        );
        setPins((prev) => prev.map((p) => (p.id === pinId ? result : p)));
        return result;
      } catch (err) {
        setError(err instanceof Error ? err.message : errorMessages.pins.update);
        return null;
      } finally {
        setLoading(false);
      }
    },
    [],
  );

  const deletePin = useCallback(async (planId: string, pinId: string): Promise<boolean> => {
    setLoading(true);
    setError(null);
    try {
      await apiClient.delete(`/api/v1/plans/${planId}/pins/${pinId}`);
      setPins((prev) => prev.filter((p) => p.id !== pinId));
      return true;
    } catch (err) {
      setError(err instanceof Error ? err.message : errorMessages.pins.delete);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  return { pins, setPins, loading, error, listPins, createPin, updatePin, deletePin };
}
