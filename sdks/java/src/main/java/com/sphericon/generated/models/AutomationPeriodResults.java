package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * One period of an automation&apos;s results. Each count is what happened in the period: anenrollment counts as entered on the Report day it began and under its outcome on the Report dayit ended, whenever it began, so an enrollment still running counts as entered only.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationPeriodResults implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationPeriodResults} and sets the default values.
     */
    public AutomationPeriodResults() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationPeriodResults}
     */
    @jakarta.annotation.Nonnull
    public static AutomationPeriodResults createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationPeriodResults();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the averageDurationSeconds property value. Mean time in whole seconds from the beginning to the end of the enrollments that ended inthe period, whatever their outcome; null when none ended
     * @return a {@link AutomationPeriodResultsAverageDurationSeconds}
     */
    @jakarta.annotation.Nullable
    public AutomationPeriodResultsAverageDurationSeconds getAverageDurationSeconds() {
        return this.backingStore.get("averageDurationSeconds");
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the completed property value. Enrollments that walked every step and ended in it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getCompleted() {
        return this.backingStore.get("completed");
    }
    /**
     * Gets the contacts property value. Distinct contacts among the enrollments that began in the period: fewer than `entered` when acontact entered more than once
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getContacts() {
        return this.backingStore.get("contacts");
    }
    /**
     * Gets the entered property value. Enrollments that began: their triggering Event occurred in it
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getEntered() {
        return this.backingStore.get("entered");
    }
    /**
     * Gets the exited property value. Enrollments that left early in it: an unsubscribe from the automation or an exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getExited() {
        return this.backingStore.get("exited");
    }
    /**
     * Gets the failed property value. Enrollments that ended in it on a step that failed
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getFailed() {
        return this.backingStore.get("failed");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("averageDurationSeconds", (n) -> { this.setAverageDurationSeconds(n.getObjectValue(AutomationPeriodResultsAverageDurationSeconds::createFromDiscriminatorValue)); });
        deserializerMap.put("completed", (n) -> { this.setCompleted(n.getIntegerValue()); });
        deserializerMap.put("contacts", (n) -> { this.setContacts(n.getIntegerValue()); });
        deserializerMap.put("entered", (n) -> { this.setEntered(n.getIntegerValue()); });
        deserializerMap.put("exited", (n) -> { this.setExited(n.getIntegerValue()); });
        deserializerMap.put("failed", (n) -> { this.setFailed(n.getIntegerValue()); });
        deserializerMap.put("from", (n) -> { this.setFrom(n.getStringValue()); });
        deserializerMap.put("goalReached", (n) -> { this.setGoalReached(n.getIntegerValue()); });
        deserializerMap.put("revenue", (n) -> { this.setRevenue(n.getObjectValue(MessageRevenue::createFromDiscriminatorValue)); });
        deserializerMap.put("revenuePerRecipient", (n) -> { this.setRevenuePerRecipient(n.getObjectValue(RevenuePerRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("skipped", (n) -> { this.setSkipped(n.getObjectValue(AutomationSkippedCounts::createFromDiscriminatorValue)); });
        deserializerMap.put("to", (n) -> { this.setTo(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the from property value. The period&apos;s first Report day, `YYYY-MM-DD` in the Workspace time zone
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFrom() {
        return this.backingStore.get("from");
    }
    /**
     * Gets the goalReached property value. Enrollments that ended in it because their goal event was recorded
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getGoalReached() {
        return this.backingStore.get("goalReached");
    }
    /**
     * Gets the revenue property value. The orders credited to the automation that were completed in the period, and the net changeof its revenue in the period: every Movement of a credited Order counts on its own day (ADR 0064)
     * @return a {@link MessageRevenue}
     */
    @jakarta.annotation.Nullable
    public MessageRevenue getRevenue() {
        return this.backingStore.get("revenue");
    }
    /**
     * Gets the revenuePerRecipient property value. The period&apos;s send cohort (ADR 0191): the revenue credited to clicks of the automation&apos;smessages sent in the period, whenever its Movements are dated, refunds included, over thetracked messages sent in it; untracked messages excluded, not revenue per Contact. It differsfrom `revenue`, which is dated by Movements.
     * @return a {@link RevenuePerRecipient}
     */
    @jakarta.annotation.Nullable
    public RevenuePerRecipient getRevenuePerRecipient() {
        return this.backingStore.get("revenuePerRecipient");
    }
    /**
     * Gets the skipped property value. Entries the entry checks refused in the period, by reason (ADR 0127), each on the Report day ofthe moment it would have begun
     * @return a {@link AutomationSkippedCounts}
     */
    @jakarta.annotation.Nullable
    public AutomationSkippedCounts getSkipped() {
        return this.backingStore.get("skipped");
    }
    /**
     * Gets the to property value. The period&apos;s last Report day, included
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTo() {
        return this.backingStore.get("to");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("averageDurationSeconds", this.getAverageDurationSeconds());
        writer.writeIntegerValue("completed", this.getCompleted());
        writer.writeIntegerValue("contacts", this.getContacts());
        writer.writeIntegerValue("entered", this.getEntered());
        writer.writeIntegerValue("exited", this.getExited());
        writer.writeIntegerValue("failed", this.getFailed());
        writer.writeStringValue("from", this.getFrom());
        writer.writeIntegerValue("goalReached", this.getGoalReached());
        writer.writeObjectValue("revenue", this.getRevenue());
        writer.writeObjectValue("revenuePerRecipient", this.getRevenuePerRecipient());
        writer.writeObjectValue("skipped", this.getSkipped());
        writer.writeStringValue("to", this.getTo());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the averageDurationSeconds property value. Mean time in whole seconds from the beginning to the end of the enrollments that ended inthe period, whatever their outcome; null when none ended
     * @param value Value to set for the averageDurationSeconds property.
     */
    public void setAverageDurationSeconds(@jakarta.annotation.Nullable final AutomationPeriodResultsAverageDurationSeconds value) {
        this.backingStore.set("averageDurationSeconds", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the completed property value. Enrollments that walked every step and ended in it
     * @param value Value to set for the completed property.
     */
    public void setCompleted(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("completed", value);
    }
    /**
     * Sets the contacts property value. Distinct contacts among the enrollments that began in the period: fewer than `entered` when acontact entered more than once
     * @param value Value to set for the contacts property.
     */
    public void setContacts(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("contacts", value);
    }
    /**
     * Sets the entered property value. Enrollments that began: their triggering Event occurred in it
     * @param value Value to set for the entered property.
     */
    public void setEntered(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("entered", value);
    }
    /**
     * Sets the exited property value. Enrollments that left early in it: an unsubscribe from the automation or an exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
     * @param value Value to set for the exited property.
     */
    public void setExited(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("exited", value);
    }
    /**
     * Sets the failed property value. Enrollments that ended in it on a step that failed
     * @param value Value to set for the failed property.
     */
    public void setFailed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("failed", value);
    }
    /**
     * Sets the from property value. The period&apos;s first Report day, `YYYY-MM-DD` in the Workspace time zone
     * @param value Value to set for the from property.
     */
    public void setFrom(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("from", value);
    }
    /**
     * Sets the goalReached property value. Enrollments that ended in it because their goal event was recorded
     * @param value Value to set for the goalReached property.
     */
    public void setGoalReached(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("goalReached", value);
    }
    /**
     * Sets the revenue property value. The orders credited to the automation that were completed in the period, and the net changeof its revenue in the period: every Movement of a credited Order counts on its own day (ADR 0064)
     * @param value Value to set for the revenue property.
     */
    public void setRevenue(@jakarta.annotation.Nullable final MessageRevenue value) {
        this.backingStore.set("revenue", value);
    }
    /**
     * Sets the revenuePerRecipient property value. The period&apos;s send cohort (ADR 0191): the revenue credited to clicks of the automation&apos;smessages sent in the period, whenever its Movements are dated, refunds included, over thetracked messages sent in it; untracked messages excluded, not revenue per Contact. It differsfrom `revenue`, which is dated by Movements.
     * @param value Value to set for the revenuePerRecipient property.
     */
    public void setRevenuePerRecipient(@jakarta.annotation.Nullable final RevenuePerRecipient value) {
        this.backingStore.set("revenuePerRecipient", value);
    }
    /**
     * Sets the skipped property value. Entries the entry checks refused in the period, by reason (ADR 0127), each on the Report day ofthe moment it would have begun
     * @param value Value to set for the skipped property.
     */
    public void setSkipped(@jakarta.annotation.Nullable final AutomationSkippedCounts value) {
        this.backingStore.set("skipped", value);
    }
    /**
     * Sets the to property value. The period&apos;s last Report day, included
     * @param value Value to set for the to property.
     */
    public void setTo(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("to", value);
    }
    /**
     * Composed type wrapper for classes {@link AutomationPeriodResultsAverageDurationSecondsMember1}, {@link Long}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class AutomationPeriodResultsAverageDurationSeconds implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link AutomationPeriodResultsAverageDurationSeconds} and sets the default values.
         */
        public AutomationPeriodResultsAverageDurationSeconds() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link AutomationPeriodResultsAverageDurationSeconds}
         */
        @jakarta.annotation.Nonnull
        public static AutomationPeriodResultsAverageDurationSeconds createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final AutomationPeriodResultsAverageDurationSeconds result = new AutomationPeriodResultsAverageDurationSeconds();
            if (parseNode.getLongValue() != null) {
                result.setInt64(parseNode.getLongValue());
            } else {
                result.setAutomationPeriodResultsAverageDurationSecondsMember1(new AutomationPeriodResultsAverageDurationSecondsMember1());
            }
            return result;
        }
        /**
         * Gets the AutomationPeriodResults_averageDurationSecondsMember1 property value. Composed type representation for type {@link AutomationPeriodResultsAverageDurationSecondsMember1}
         * @return a {@link AutomationPeriodResultsAverageDurationSecondsMember1}
         */
        @jakarta.annotation.Nullable
        public AutomationPeriodResultsAverageDurationSecondsMember1 getAutomationPeriodResultsAverageDurationSecondsMember1() {
            return this.backingStore.get("automationPeriodResultsAverageDurationSecondsMember1");
        }
        /**
         * Gets the backingStore property value. Stores model information.
         * @return a {@link BackingStore}
         */
        @jakarta.annotation.Nonnull
        public BackingStore getBackingStore() {
            return this.backingStore;
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getAutomationPeriodResultsAverageDurationSecondsMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getAutomationPeriodResultsAverageDurationSecondsMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the int64 property value. Composed type representation for type {@link Long}
         * @return a {@link Long}
         */
        @jakarta.annotation.Nullable
        public Long getInt64() {
            return this.backingStore.get("int64");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInt64() != null) {
                writer.writeLongValue(null, this.getInt64());
            } else {
                writer.writeObjectValue(null, this.getAutomationPeriodResultsAverageDurationSecondsMember1());
            }
        }
        /**
         * Sets the AutomationPeriodResults_averageDurationSecondsMember1 property value. Composed type representation for type {@link AutomationPeriodResultsAverageDurationSecondsMember1}
         * @param value Value to set for the AutomationPeriodResults_averageDurationSecondsMember1 property.
         */
        public void setAutomationPeriodResultsAverageDurationSecondsMember1(@jakarta.annotation.Nullable final AutomationPeriodResultsAverageDurationSecondsMember1 value) {
            this.backingStore.set("automationPeriodResultsAverageDurationSecondsMember1", value);
        }
        /**
         * Sets the backingStore property value. Stores model information.
         * @param value Value to set for the backingStore property.
         */
        public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
            Objects.requireNonNull(value);
            this.backingStore = value;
        }
        /**
         * Sets the int64 property value. Composed type representation for type {@link Long}
         * @param value Value to set for the int64 property.
         */
        public void setInt64(@jakarta.annotation.Nullable final Long value) {
            this.backingStore.set("int64", value);
        }
    }
}
