package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
import java.util.UUID;
/**
 * The messages of one send Step, over every version that had it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationStepFigures implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationStepFigures} and sets the default values.
     */
    public AutomationStepFigures() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationStepFigures}
     */
    @jakarta.annotation.Nonnull
    public static AutomationStepFigures createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationStepFigures();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("figures", (n) -> { this.setFigures(n.getObjectValue(AutomationChannelFigures::createFromDiscriminatorValue)); });
        deserializerMap.put("revenuePerRecipient", (n) -> { this.setRevenuePerRecipient(n.getObjectValue(RevenuePerRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("sent", (n) -> { this.setSent(n.getIntegerValue()); });
        deserializerMap.put("singleZone", (n) -> { this.setSingleZone(n.getIntegerValue()); });
        deserializerMap.put("skipped", (n) -> { this.setSkipped(n.getIntegerValue()); });
        deserializerMap.put("skippedByReason", (n) -> { this.setSkippedByReason(n.getCollectionOfObjectValues(SkippedReasonCount::createFromDiscriminatorValue)); });
        deserializerMap.put("stepId", (n) -> { this.setStepId(n.getUUIDValue()); });
        deserializerMap.put("unconfirmed", (n) -> { this.setUnconfirmed(n.getIntegerValue()); });
        deserializerMap.put("waitingByCause", (n) -> { this.setWaitingByCause(n.getCollectionOfObjectValues(DeferralCauseCount::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the figures property value. Delivery and engagement on the Step&apos;s Channel across its sending versions
     * @return a {@link AutomationChannelFigures}
     */
    @jakarta.annotation.Nullable
    public AutomationChannelFigures getFigures() {
        return this.backingStore.get("figures");
    }
    /**
     * Gets the revenuePerRecipient property value. The revenue of the Orders credited to clicks of the Step&apos;s messages over its tracked messages,over every version that had the Step (ADR 0191): every Automation credit names its Step, so theSteps&apos; amounts and tracked messages add up to the automation&apos;s `revenuePerRecipient`
     * @return a {@link RevenuePerRecipient}
     */
    @jakarta.annotation.Nullable
    public RevenuePerRecipient getRevenuePerRecipient() {
        return this.backingStore.get("revenuePerRecipient");
    }
    /**
     * Gets the sent property value. Messages the provider accepted
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSent() {
        return this.backingStore.get("sent");
    }
    /**
     * Gets the singleZone property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): therecipient could be in one zone only. Zero on a Channel with no Sending window.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSingleZone() {
        return this.backingStore.get("singleZone");
    }
    /**
     * Gets the skipped property value. Messages skipped: the contact had no address on the step&apos;s Channel, had opted out of it, orwas suppressed. The enrollment moved on to the next step.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSkipped() {
        return this.backingStore.get("skipped");
    }
    /**
     * Gets the skippedByReason property value. The skipped messages by Skipped reason (ADR 0178): every reason of the closed list in itsorder, one none was skipped for at zero; they add up to `skipped`
     * @return a {@link java.util.List<SkippedReasonCount>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SkippedReasonCount> getSkippedByReason() {
        return this.backingStore.get("skippedByReason");
    }
    /**
     * Gets the stepId property value. The Step&apos;s id, the same in every version
     * @return a {@link UUID}
     */
    @jakarta.annotation.Nullable
    public UUID getStepId() {
        return this.backingStore.get("stepId");
    }
    /**
     * Gets the unconfirmed property value. Messages handed to the provider whose answer never came (ADR 0245): never sent again, and theenrollment moved on to the next step as after a sent one. Not in `sent`
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getUnconfirmed() {
        return this.backingStore.get("unconfirmed");
    }
    /**
     * Gets the waitingByCause property value. The active enrollments standing on the Step whose send waits now, by the cause of its latestDeferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero
     * @return a {@link java.util.List<DeferralCauseCount>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<DeferralCauseCount> getWaitingByCause() {
        return this.backingStore.get("waitingByCause");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("figures", this.getFigures());
        writer.writeObjectValue("revenuePerRecipient", this.getRevenuePerRecipient());
        writer.writeIntegerValue("sent", this.getSent());
        writer.writeIntegerValue("singleZone", this.getSingleZone());
        writer.writeIntegerValue("skipped", this.getSkipped());
        writer.writeCollectionOfObjectValues("skippedByReason", this.getSkippedByReason());
        writer.writeUUIDValue("stepId", this.getStepId());
        writer.writeIntegerValue("unconfirmed", this.getUnconfirmed());
        writer.writeCollectionOfObjectValues("waitingByCause", this.getWaitingByCause());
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
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the figures property value. Delivery and engagement on the Step&apos;s Channel across its sending versions
     * @param value Value to set for the figures property.
     */
    public void setFigures(@jakarta.annotation.Nullable final AutomationChannelFigures value) {
        this.backingStore.set("figures", value);
    }
    /**
     * Sets the revenuePerRecipient property value. The revenue of the Orders credited to clicks of the Step&apos;s messages over its tracked messages,over every version that had the Step (ADR 0191): every Automation credit names its Step, so theSteps&apos; amounts and tracked messages add up to the automation&apos;s `revenuePerRecipient`
     * @param value Value to set for the revenuePerRecipient property.
     */
    public void setRevenuePerRecipient(@jakarta.annotation.Nullable final RevenuePerRecipient value) {
        this.backingStore.set("revenuePerRecipient", value);
    }
    /**
     * Sets the sent property value. Messages the provider accepted
     * @param value Value to set for the sent property.
     */
    public void setSent(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sent", value);
    }
    /**
     * Sets the singleZone property value. Messages sent whose Sending window judged them by a single time zone (ADR 0134): therecipient could be in one zone only. Zero on a Channel with no Sending window.
     * @param value Value to set for the singleZone property.
     */
    public void setSingleZone(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("singleZone", value);
    }
    /**
     * Sets the skipped property value. Messages skipped: the contact had no address on the step&apos;s Channel, had opted out of it, orwas suppressed. The enrollment moved on to the next step.
     * @param value Value to set for the skipped property.
     */
    public void setSkipped(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("skipped", value);
    }
    /**
     * Sets the skippedByReason property value. The skipped messages by Skipped reason (ADR 0178): every reason of the closed list in itsorder, one none was skipped for at zero; they add up to `skipped`
     * @param value Value to set for the skippedByReason property.
     */
    public void setSkippedByReason(@jakarta.annotation.Nullable final java.util.List<SkippedReasonCount> value) {
        this.backingStore.set("skippedByReason", value);
    }
    /**
     * Sets the stepId property value. The Step&apos;s id, the same in every version
     * @param value Value to set for the stepId property.
     */
    public void setStepId(@jakarta.annotation.Nullable final UUID value) {
        this.backingStore.set("stepId", value);
    }
    /**
     * Sets the unconfirmed property value. Messages handed to the provider whose answer never came (ADR 0245): never sent again, and theenrollment moved on to the next step as after a sent one. Not in `sent`
     * @param value Value to set for the unconfirmed property.
     */
    public void setUnconfirmed(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("unconfirmed", value);
    }
    /**
     * Sets the waitingByCause property value. The active enrollments standing on the Step whose send waits now, by the cause of its latestDeferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero
     * @param value Value to set for the waitingByCause property.
     */
    public void setWaitingByCause(@jakarta.annotation.Nullable final java.util.List<DeferralCauseCount> value) {
        this.backingStore.set("waitingByCause", value);
    }
}
