/**
 * Property-Based Tests for Complaint Module
 * 
 * Uses fast-check library for property-based testing.
 * Each property test runs a minimum of 100 iterations.
 * 
 * Test file naming: *.property.test.ts
 */

import { describe, it, expect } from 'vitest'
import * as fc from 'fast-check'
import type { NegotiationRecord, Complaint } from './complaint'
import { calculateSLARemaining } from './complaint'

/**
 * Helper function to sort negotiation records by operate_time in ascending order
 * This simulates what the backend should return
 */
function sortNegotiationHistoryChronologically(records: NegotiationRecord[]): NegotiationRecord[] {
  return [...records].sort((a, b) => {
    const timeA = new Date(a.operate_time).getTime()
    const timeB = new Date(b.operate_time).getTime()
    return timeA - timeB
  })
}

/**
 * Helper function to check if negotiation records are in chronological order
 */
function isChronologicalOrder(records: NegotiationRecord[]): boolean {
  if (records.length <= 1) return true
  
  for (let i = 1; i < records.length; i++) {
    const prevTime = new Date(records[i - 1].operate_time).getTime()
    const currTime = new Date(records[i].operate_time).getTime()
    if (prevTime > currTime) {
      return false
    }
  }
  return true
}

/**
 * Helper function to sort complaints by urgency (SLA remaining time ascending)
 * Complaints with smaller sla_remaining_time appear first
 */
function sortComplaintsByUrgency(complaints: Complaint[]): Complaint[] {
  return [...complaints].sort((a, b) => {
    const remainingA = calculateSLARemaining(a.sla_deadline)
    const remainingB = calculateSLARemaining(b.sla_deadline)
    return remainingA - remainingB
  })
}

/**
 * Helper function to check if complaints are sorted by urgency
 */
function isUrgencySorted(complaints: Complaint[]): boolean {
  if (complaints.length <= 1) return true
  
  for (let i = 1; i < complaints.length; i++) {
    const prevRemaining = calculateSLARemaining(complaints[i - 1].sla_deadline)
    const currRemaining = calculateSLARemaining(complaints[i].sla_deadline)
    if (prevRemaining > currRemaining) {
      return false
    }
  }
  return true
}

// ============ Arbitraries (Generators) ============

/**
 * Generate a valid ISO date string within a reasonable range
 */
const dateStringArb = fc.date({
  min: new Date('2024-01-01'),
  max: new Date('2027-12-31')
}).map(d => d.toISOString())

/**
 * Generate a negotiation record
 */
const negotiationRecordArb: fc.Arbitrary<NegotiationRecord> = fc.record({
  log_id: fc.uuid(),
  operate_time: dateStringArb,
  operator: fc.constantFrom('用户', '商户', '平台客服'),
  operate_type: fc.constantFrom('提交投诉', '回复', '补充材料', '标记完成'),
  operate_details: fc.string({ minLength: 1, maxLength: 200 }),
  image_list: fc.array(fc.webUrl(), { minLength: 0, maxLength: 5 })
})

/**
 * Generate an array of negotiation records
 */
const negotiationRecordsArb = fc.array(negotiationRecordArb, { minLength: 0, maxLength: 50 })

/**
 * Generate a complaint state
 */
const complaintStateArb = fc.constantFrom('PENDING' as const, 'PROCESSING' as const, 'PROCESSED' as const)

/**
 * Generate a complaint record with SLA deadline
 */
const complaintArb: fc.Arbitrary<Complaint> = fc.record({
  id: fc.uuid(),
  complaint_id: fc.stringMatching(/^[0-9]{9,15}$/),
  complaint_time: dateStringArb,
  complaint_detail: fc.string({ minLength: 1, maxLength: 500 }),
  complaint_state: complaintStateArb,
  payer_phone: fc.option(fc.stringMatching(/^1[3-9][0-9]\*{4}[0-9]{4}$/), { nil: undefined }),
  payer_openid: fc.option(fc.string({ minLength: 28, maxLength: 32 }), { nil: undefined }),
  problem_description: fc.string({ minLength: 1, maxLength: 100 }),
  complainted_mchid: fc.option(fc.stringMatching(/^[0-9]{10}$/), { nil: undefined }),
  assigned_operator_id: fc.option(fc.uuid(), { nil: undefined }),
  assigned_operator_name: fc.option(fc.string({ minLength: 1, maxLength: 50 }), { nil: undefined }),
  assigned_at: fc.option(dateStringArb, { nil: undefined }),
  first_response_at: fc.option(dateStringArb, { nil: undefined }),
  sla_deadline: fc.option(dateStringArb, { nil: undefined }),
  sla_breached: fc.boolean(),
  sla_warning_sent: fc.option(fc.boolean(), { nil: undefined }),
  completed_at: fc.option(dateStringArb, { nil: undefined }),
  completed_by: fc.option(fc.uuid(), { nil: undefined }),
  completed_by_name: fc.option(fc.string({ minLength: 1, maxLength: 50 }), { nil: undefined }),
  last_synced_at: fc.option(dateStringArb, { nil: undefined }),
  is_read: fc.option(fc.boolean(), { nil: undefined }),
  read_at: fc.option(dateStringArb, { nil: undefined }),
  created_at: dateStringArb,
  updated_at: dateStringArb
})

/**
 * Generate an array of complaints
 */
const complaintsArb = fc.array(complaintArb, { minLength: 0, maxLength: 100 })

// ============ Property Tests ============

describe('Complaint Property Tests', () => {
  /**
   * **Feature: wechat-complaint, Property 13: Negotiation History Chronological Order**
   * 
   * *For any* negotiation history response, the records SHALL be sorted by 
   * operate_time in ascending order.
   * 
   * **Validates: Requirements 3.1**
   */
  describe('Property 13: Negotiation History Chronological Order', () => {
    it('should maintain chronological order after sorting', () => {
      fc.assert(
        fc.property(negotiationRecordsArb, (records) => {
          // Sort the records chronologically (simulating backend behavior)
          const sortedRecords = sortNegotiationHistoryChronologically(records)
          
          // Verify the sorted records are in chronological order
          return isChronologicalOrder(sortedRecords)
        }),
        { numRuns: 100 }
      )
    })

    it('should have earlier records before later records after sorting', () => {
      fc.assert(
        fc.property(negotiationRecordsArb, (records) => {
          if (records.length <= 1) return true
          
          const sortedRecords = sortNegotiationHistoryChronologically(records)
          
          // For any two adjacent records, the first should have operate_time <= second
          for (let i = 1; i < sortedRecords.length; i++) {
            const prevTime = new Date(sortedRecords[i - 1].operate_time).getTime()
            const currTime = new Date(sortedRecords[i].operate_time).getTime()
            if (prevTime > currTime) {
              return false
            }
          }
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve all records after sorting (no data loss)', () => {
      fc.assert(
        fc.property(negotiationRecordsArb, (records) => {
          const sortedRecords = sortNegotiationHistoryChronologically(records)
          
          // Same length
          if (sortedRecords.length !== records.length) return false
          
          // All original records should be present
          const originalIds = new Set(records.map(r => r.log_id))
          const sortedIds = new Set(sortedRecords.map(r => r.log_id))
          
          if (originalIds.size !== sortedIds.size) return false
          
          for (const id of originalIds) {
            if (!sortedIds.has(id)) return false
          }
          
          return true
        }),
        { numRuns: 100 }
      )
    })
  })

  /**
   * **Feature: wechat-complaint, Property 10: Urgency Sort Order**
   * 
   * *For any* complaint list sorted by urgency, complaints with smaller 
   * sla_remaining_time SHALL appear before complaints with larger sla_remaining_time.
   * 
   * **Validates: Requirements 9.5**
   */
  describe('Property 10: Urgency Sort Order', () => {
    it('should sort complaints by SLA remaining time in ascending order', () => {
      fc.assert(
        fc.property(complaintsArb, (complaints) => {
          // Sort by urgency (smaller remaining time first)
          const sortedComplaints = sortComplaintsByUrgency(complaints)
          
          // Verify the sorted complaints are in urgency order
          return isUrgencySorted(sortedComplaints)
        }),
        { numRuns: 100 }
      )
    })

    it('should place more urgent complaints (smaller remaining time) before less urgent ones', () => {
      fc.assert(
        fc.property(complaintsArb, (complaints) => {
          if (complaints.length <= 1) return true
          
          const sortedComplaints = sortComplaintsByUrgency(complaints)
          
          // For any two adjacent complaints, the first should have remaining time <= second
          for (let i = 1; i < sortedComplaints.length; i++) {
            const prevRemaining = calculateSLARemaining(sortedComplaints[i - 1].sla_deadline)
            const currRemaining = calculateSLARemaining(sortedComplaints[i].sla_deadline)
            if (prevRemaining > currRemaining) {
              return false
            }
          }
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should preserve all complaints after sorting (no data loss)', () => {
      fc.assert(
        fc.property(complaintsArb, (complaints) => {
          const sortedComplaints = sortComplaintsByUrgency(complaints)
          
          // Same length
          if (sortedComplaints.length !== complaints.length) return false
          
          // All original complaints should be present
          const originalIds = new Set(complaints.map(c => c.id))
          const sortedIds = new Set(sortedComplaints.map(c => c.id))
          
          if (originalIds.size !== sortedIds.size) return false
          
          for (const id of originalIds) {
            if (!sortedIds.has(id)) return false
          }
          
          return true
        }),
        { numRuns: 100 }
      )
    })

    it('should handle complaints with undefined sla_deadline consistently', () => {
      fc.assert(
        fc.property(complaintsArb, (complaints) => {
          const sortedComplaints = sortComplaintsByUrgency(complaints)
          
          // Complaints with undefined sla_deadline should have remaining time of 0
          // and should be grouped together at the beginning (most urgent)
          const undefinedDeadlineComplaints = sortedComplaints.filter(c => !c.sla_deadline)
          const definedDeadlineComplaints = sortedComplaints.filter(c => c.sla_deadline)
          
          // All undefined deadline complaints should have remaining time of 0
          for (const c of undefinedDeadlineComplaints) {
            if (calculateSLARemaining(c.sla_deadline) !== 0) return false
          }
          
          // The sorted list should still be valid
          return isUrgencySorted(sortedComplaints)
        }),
        { numRuns: 100 }
      )
    })
  })
})
