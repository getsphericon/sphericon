package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Composed type wrapper for classes {@link ApplyTagStep}, {@link BranchStep}, {@link EmailStep}, {@link EndStep}, {@link EnrollStep}, {@link HttpStep}, {@link NotifyStep}, {@link RecordOptOutStep}, {@link RemoveTagStep}, {@link SetFieldStep}, {@link SmsStep}, {@link SplitStep}, {@link TelegramStep}, {@link WaitForEventStep}, {@link WaitStep}, {@link WaitUntilStep}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationStep implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationStep} and sets the default values.
     */
    public AutomationStep() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationStep}
     */
    @jakarta.annotation.Nonnull
    public static AutomationStep createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AutomationStep result = new AutomationStep();
        final ParseNode mappingValueNode = parseNode.getChildNode("type");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("apply_tag".equalsIgnoreCase(mappingValue)) {
                result.setApplyTagStep(new ApplyTagStep());
            } else if ("branch".equalsIgnoreCase(mappingValue)) {
                result.setBranchStep(new BranchStep());
            } else if ("email".equalsIgnoreCase(mappingValue)) {
                result.setEmailStep(new EmailStep());
            } else if ("end".equalsIgnoreCase(mappingValue)) {
                result.setEndStep(new EndStep());
            } else if ("enroll".equalsIgnoreCase(mappingValue)) {
                result.setEnrollStep(new EnrollStep());
            } else if ("http".equalsIgnoreCase(mappingValue)) {
                result.setHttpStep(new HttpStep());
            } else if ("notify".equalsIgnoreCase(mappingValue)) {
                result.setNotifyStep(new NotifyStep());
            } else if ("record_opt_out".equalsIgnoreCase(mappingValue)) {
                result.setRecordOptOutStep(new RecordOptOutStep());
            } else if ("remove_tag".equalsIgnoreCase(mappingValue)) {
                result.setRemoveTagStep(new RemoveTagStep());
            } else if ("set_field".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldStep(new SetFieldStep());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setSmsStep(new SmsStep());
            } else if ("split".equalsIgnoreCase(mappingValue)) {
                result.setSplitStep(new SplitStep());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setTelegramStep(new TelegramStep());
            } else if ("wait_for_event".equalsIgnoreCase(mappingValue)) {
                result.setWaitForEventStep(new WaitForEventStep());
            } else if ("wait".equalsIgnoreCase(mappingValue)) {
                result.setWaitStep(new WaitStep());
            } else if ("wait_until".equalsIgnoreCase(mappingValue)) {
                result.setWaitUntilStep(new WaitUntilStep());
            }
        }
        return result;
    }
    /**
     * Gets the ApplyTagStep property value. Composed type representation for type {@link ApplyTagStep}
     * @return a {@link ApplyTagStep}
     */
    @jakarta.annotation.Nullable
    public ApplyTagStep getApplyTagStep() {
        return this.backingStore.get("applyTagStep");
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
     * Gets the BranchStep property value. Composed type representation for type {@link BranchStep}
     * @return a {@link BranchStep}
     */
    @jakarta.annotation.Nullable
    public BranchStep getBranchStep() {
        return this.backingStore.get("branchStep");
    }
    /**
     * Gets the EmailStep property value. Composed type representation for type {@link EmailStep}
     * @return a {@link EmailStep}
     */
    @jakarta.annotation.Nullable
    public EmailStep getEmailStep() {
        return this.backingStore.get("emailStep");
    }
    /**
     * Gets the EndStep property value. Composed type representation for type {@link EndStep}
     * @return a {@link EndStep}
     */
    @jakarta.annotation.Nullable
    public EndStep getEndStep() {
        return this.backingStore.get("endStep");
    }
    /**
     * Gets the EnrollStep property value. Composed type representation for type {@link EnrollStep}
     * @return a {@link EnrollStep}
     */
    @jakarta.annotation.Nullable
    public EnrollStep getEnrollStep() {
        return this.backingStore.get("enrollStep");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getApplyTagStep() != null) {
            return this.getApplyTagStep().getFieldDeserializers();
        } else if (this.getBranchStep() != null) {
            return this.getBranchStep().getFieldDeserializers();
        } else if (this.getEmailStep() != null) {
            return this.getEmailStep().getFieldDeserializers();
        } else if (this.getEndStep() != null) {
            return this.getEndStep().getFieldDeserializers();
        } else if (this.getEnrollStep() != null) {
            return this.getEnrollStep().getFieldDeserializers();
        } else if (this.getHttpStep() != null) {
            return this.getHttpStep().getFieldDeserializers();
        } else if (this.getNotifyStep() != null) {
            return this.getNotifyStep().getFieldDeserializers();
        } else if (this.getRecordOptOutStep() != null) {
            return this.getRecordOptOutStep().getFieldDeserializers();
        } else if (this.getRemoveTagStep() != null) {
            return this.getRemoveTagStep().getFieldDeserializers();
        } else if (this.getSetFieldStep() != null) {
            return this.getSetFieldStep().getFieldDeserializers();
        } else if (this.getSmsStep() != null) {
            return this.getSmsStep().getFieldDeserializers();
        } else if (this.getSplitStep() != null) {
            return this.getSplitStep().getFieldDeserializers();
        } else if (this.getTelegramStep() != null) {
            return this.getTelegramStep().getFieldDeserializers();
        } else if (this.getWaitForEventStep() != null) {
            return this.getWaitForEventStep().getFieldDeserializers();
        } else if (this.getWaitStep() != null) {
            return this.getWaitStep().getFieldDeserializers();
        } else if (this.getWaitUntilStep() != null) {
            return this.getWaitUntilStep().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the HttpStep property value. Composed type representation for type {@link HttpStep}
     * @return a {@link HttpStep}
     */
    @jakarta.annotation.Nullable
    public HttpStep getHttpStep() {
        return this.backingStore.get("httpStep");
    }
    /**
     * Gets the NotifyStep property value. Composed type representation for type {@link NotifyStep}
     * @return a {@link NotifyStep}
     */
    @jakarta.annotation.Nullable
    public NotifyStep getNotifyStep() {
        return this.backingStore.get("notifyStep");
    }
    /**
     * Gets the RecordOptOutStep property value. Composed type representation for type {@link RecordOptOutStep}
     * @return a {@link RecordOptOutStep}
     */
    @jakarta.annotation.Nullable
    public RecordOptOutStep getRecordOptOutStep() {
        return this.backingStore.get("recordOptOutStep");
    }
    /**
     * Gets the RemoveTagStep property value. Composed type representation for type {@link RemoveTagStep}
     * @return a {@link RemoveTagStep}
     */
    @jakarta.annotation.Nullable
    public RemoveTagStep getRemoveTagStep() {
        return this.backingStore.get("removeTagStep");
    }
    /**
     * Gets the SetFieldStep property value. Composed type representation for type {@link SetFieldStep}
     * @return a {@link SetFieldStep}
     */
    @jakarta.annotation.Nullable
    public SetFieldStep getSetFieldStep() {
        return this.backingStore.get("setFieldStep");
    }
    /**
     * Gets the SmsStep property value. Composed type representation for type {@link SmsStep}
     * @return a {@link SmsStep}
     */
    @jakarta.annotation.Nullable
    public SmsStep getSmsStep() {
        return this.backingStore.get("smsStep");
    }
    /**
     * Gets the SplitStep property value. Composed type representation for type {@link SplitStep}
     * @return a {@link SplitStep}
     */
    @jakarta.annotation.Nullable
    public SplitStep getSplitStep() {
        return this.backingStore.get("splitStep");
    }
    /**
     * Gets the TelegramStep property value. Composed type representation for type {@link TelegramStep}
     * @return a {@link TelegramStep}
     */
    @jakarta.annotation.Nullable
    public TelegramStep getTelegramStep() {
        return this.backingStore.get("telegramStep");
    }
    /**
     * Gets the WaitForEventStep property value. Composed type representation for type {@link WaitForEventStep}
     * @return a {@link WaitForEventStep}
     */
    @jakarta.annotation.Nullable
    public WaitForEventStep getWaitForEventStep() {
        return this.backingStore.get("waitForEventStep");
    }
    /**
     * Gets the WaitStep property value. Composed type representation for type {@link WaitStep}
     * @return a {@link WaitStep}
     */
    @jakarta.annotation.Nullable
    public WaitStep getWaitStep() {
        return this.backingStore.get("waitStep");
    }
    /**
     * Gets the WaitUntilStep property value. Composed type representation for type {@link WaitUntilStep}
     * @return a {@link WaitUntilStep}
     */
    @jakarta.annotation.Nullable
    public WaitUntilStep getWaitUntilStep() {
        return this.backingStore.get("waitUntilStep");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getApplyTagStep() != null) {
            writer.writeObjectValue(null, this.getApplyTagStep());
        } else if (this.getBranchStep() != null) {
            writer.writeObjectValue(null, this.getBranchStep());
        } else if (this.getEmailStep() != null) {
            writer.writeObjectValue(null, this.getEmailStep());
        } else if (this.getEndStep() != null) {
            writer.writeObjectValue(null, this.getEndStep());
        } else if (this.getEnrollStep() != null) {
            writer.writeObjectValue(null, this.getEnrollStep());
        } else if (this.getHttpStep() != null) {
            writer.writeObjectValue(null, this.getHttpStep());
        } else if (this.getNotifyStep() != null) {
            writer.writeObjectValue(null, this.getNotifyStep());
        } else if (this.getRecordOptOutStep() != null) {
            writer.writeObjectValue(null, this.getRecordOptOutStep());
        } else if (this.getRemoveTagStep() != null) {
            writer.writeObjectValue(null, this.getRemoveTagStep());
        } else if (this.getSetFieldStep() != null) {
            writer.writeObjectValue(null, this.getSetFieldStep());
        } else if (this.getSmsStep() != null) {
            writer.writeObjectValue(null, this.getSmsStep());
        } else if (this.getSplitStep() != null) {
            writer.writeObjectValue(null, this.getSplitStep());
        } else if (this.getTelegramStep() != null) {
            writer.writeObjectValue(null, this.getTelegramStep());
        } else if (this.getWaitForEventStep() != null) {
            writer.writeObjectValue(null, this.getWaitForEventStep());
        } else if (this.getWaitStep() != null) {
            writer.writeObjectValue(null, this.getWaitStep());
        } else if (this.getWaitUntilStep() != null) {
            writer.writeObjectValue(null, this.getWaitUntilStep());
        }
    }
    /**
     * Sets the ApplyTagStep property value. Composed type representation for type {@link ApplyTagStep}
     * @param value Value to set for the ApplyTagStep property.
     */
    public void setApplyTagStep(@jakarta.annotation.Nullable final ApplyTagStep value) {
        this.backingStore.set("applyTagStep", value);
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
     * Sets the BranchStep property value. Composed type representation for type {@link BranchStep}
     * @param value Value to set for the BranchStep property.
     */
    public void setBranchStep(@jakarta.annotation.Nullable final BranchStep value) {
        this.backingStore.set("branchStep", value);
    }
    /**
     * Sets the EmailStep property value. Composed type representation for type {@link EmailStep}
     * @param value Value to set for the EmailStep property.
     */
    public void setEmailStep(@jakarta.annotation.Nullable final EmailStep value) {
        this.backingStore.set("emailStep", value);
    }
    /**
     * Sets the EndStep property value. Composed type representation for type {@link EndStep}
     * @param value Value to set for the EndStep property.
     */
    public void setEndStep(@jakarta.annotation.Nullable final EndStep value) {
        this.backingStore.set("endStep", value);
    }
    /**
     * Sets the EnrollStep property value. Composed type representation for type {@link EnrollStep}
     * @param value Value to set for the EnrollStep property.
     */
    public void setEnrollStep(@jakarta.annotation.Nullable final EnrollStep value) {
        this.backingStore.set("enrollStep", value);
    }
    /**
     * Sets the HttpStep property value. Composed type representation for type {@link HttpStep}
     * @param value Value to set for the HttpStep property.
     */
    public void setHttpStep(@jakarta.annotation.Nullable final HttpStep value) {
        this.backingStore.set("httpStep", value);
    }
    /**
     * Sets the NotifyStep property value. Composed type representation for type {@link NotifyStep}
     * @param value Value to set for the NotifyStep property.
     */
    public void setNotifyStep(@jakarta.annotation.Nullable final NotifyStep value) {
        this.backingStore.set("notifyStep", value);
    }
    /**
     * Sets the RecordOptOutStep property value. Composed type representation for type {@link RecordOptOutStep}
     * @param value Value to set for the RecordOptOutStep property.
     */
    public void setRecordOptOutStep(@jakarta.annotation.Nullable final RecordOptOutStep value) {
        this.backingStore.set("recordOptOutStep", value);
    }
    /**
     * Sets the RemoveTagStep property value. Composed type representation for type {@link RemoveTagStep}
     * @param value Value to set for the RemoveTagStep property.
     */
    public void setRemoveTagStep(@jakarta.annotation.Nullable final RemoveTagStep value) {
        this.backingStore.set("removeTagStep", value);
    }
    /**
     * Sets the SetFieldStep property value. Composed type representation for type {@link SetFieldStep}
     * @param value Value to set for the SetFieldStep property.
     */
    public void setSetFieldStep(@jakarta.annotation.Nullable final SetFieldStep value) {
        this.backingStore.set("setFieldStep", value);
    }
    /**
     * Sets the SmsStep property value. Composed type representation for type {@link SmsStep}
     * @param value Value to set for the SmsStep property.
     */
    public void setSmsStep(@jakarta.annotation.Nullable final SmsStep value) {
        this.backingStore.set("smsStep", value);
    }
    /**
     * Sets the SplitStep property value. Composed type representation for type {@link SplitStep}
     * @param value Value to set for the SplitStep property.
     */
    public void setSplitStep(@jakarta.annotation.Nullable final SplitStep value) {
        this.backingStore.set("splitStep", value);
    }
    /**
     * Sets the TelegramStep property value. Composed type representation for type {@link TelegramStep}
     * @param value Value to set for the TelegramStep property.
     */
    public void setTelegramStep(@jakarta.annotation.Nullable final TelegramStep value) {
        this.backingStore.set("telegramStep", value);
    }
    /**
     * Sets the WaitForEventStep property value. Composed type representation for type {@link WaitForEventStep}
     * @param value Value to set for the WaitForEventStep property.
     */
    public void setWaitForEventStep(@jakarta.annotation.Nullable final WaitForEventStep value) {
        this.backingStore.set("waitForEventStep", value);
    }
    /**
     * Sets the WaitStep property value. Composed type representation for type {@link WaitStep}
     * @param value Value to set for the WaitStep property.
     */
    public void setWaitStep(@jakarta.annotation.Nullable final WaitStep value) {
        this.backingStore.set("waitStep", value);
    }
    /**
     * Sets the WaitUntilStep property value. Composed type representation for type {@link WaitUntilStep}
     * @param value Value to set for the WaitUntilStep property.
     */
    public void setWaitUntilStep(@jakarta.annotation.Nullable final WaitUntilStep value) {
        this.backingStore.set("waitUntilStep", value);
    }
}
