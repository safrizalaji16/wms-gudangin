import { useState } from "react";
import { alertError, askCancellationReason, notifySuccess } from "../libs/alert";
import { extractApiError } from "../utils/errors";

export default function useCancelTransaction(config, onCancelled) {
  const [cancellingId, setCancellingId] = useState("");

  async function cancel(transaction) {
    const id = transaction[config.idKey];
    const documentName = `${config.name.toLowerCase()} ${transaction[config.noKey]}`;
    const reason = await askCancellationReason(documentName);
    if (!reason) return;

    setCancellingId(id);
    try {
      await config.api.cancel(id, reason);
      notifySuccess(`${config.name} ${transaction[config.noKey]} dibatalkan.`);
      onCancelled();
    } catch (error) {
      await alertError(extractApiError(error));
    } finally {
      setCancellingId("");
    }
  }

  return { cancel, cancellingId };
}
