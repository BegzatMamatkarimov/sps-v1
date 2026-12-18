import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { Achievement } from './achievements.types'
import type { ReviewInbox, ReviewInput, ReviewStatus } from './advisor.types'
import { API, request } from './client'

/** The advisor's inbox for one status; PENDING oldest first. */
export function useReviews(status: ReviewStatus) {
  return useQuery({
    queryKey: ['advisor', 'reviews', { status }],
    queryFn: () => request<ReviewInbox>('GET', `${API}/advisor/reviews?status=${status}`),
  })
}

/** Number of achievements waiting for review (the badge in the sidebar). */
export function usePendingReviewCount(): number | undefined {
  return useReviews('PENDING').data?.total
}

export function useReview(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: ReviewInput) =>
      request<Achievement>('POST', `${API}/achievements/${id}/review`, input),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: ['advisor'] }),
        qc.invalidateQueries({ queryKey: ['achievements'] }),
        qc.invalidateQueries({ queryKey: ['student'] }),
      ]),
  })
}
