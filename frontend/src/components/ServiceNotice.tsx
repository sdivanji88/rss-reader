export default function ServiceNotice() {
  return (
    <p role="alert" className="mt-2 text-sm text-danger">
      This request failed. Check the API keys in <code>ai-service/.env</code> and
      start the optional service with <code>make ai-service</code>. You can still
      read your subscriptions without it.
    </p>
  );
}
