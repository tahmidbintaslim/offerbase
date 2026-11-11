import { useQuery } from "@tanstack/react-query";
import { api, unwrap } from "../api/client";
import { StateView } from "../components/StateView";

export function JobsPage() {
  const jobs = useQuery({ queryKey: ["jobs"], queryFn: () => unwrap(api.GET("/api/jobs")) });
  return (
    <>
      <h1>Jobs</h1>
      <StateView query={jobs} isEmpty={(d) => d.length === 0} empty={<p>No jobs yet.</p>}>
        {(list) => (
          <ul>
            {list.map((j) => (
              <li key={j.id}>{j.title}</li>
            ))}
          </ul>
        )}
      </StateView>
    </>
  );
}
