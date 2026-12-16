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
 * Composed type wrapper for classes {@link ApplyTagStepInput}, {@link BranchStepInput}, {@link EmailStepInput}, {@link EndStepInput}, {@link EnrollStepInput}, {@link HttpStepInput}, {@link NotifyStepInput}, {@link RecordOptOutStepInput}, {@link RemoveTagStepInput}, {@link SetFieldStepInput}, {@link SmsStepInput}, {@link SplitStepInput}, {@link TelegramStepInput}, {@link WaitForEventStepInput}, {@link WaitStepInput}, {@link WaitUntilStepInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationStepInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationStepInput} and sets the default values.
     */
    public AutomationStepInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationStepInput}
     */
    @jakarta.annotation.Nonnull
    public static AutomationStepInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final AutomationStepInput result = new AutomationStepInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("type");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("apply_tag".equalsIgnoreCase(mappingValue)) {
                result.setApplyTagStepInput(new ApplyTagStepInput());
            } else if ("branch".equalsIgnoreCase(mappingValue)) {
                result.setBranchStepInput(new BranchStepInput());
            } else if ("email".equalsIgnoreCase(mappingValue)) {
                result.setEmailStepInput(new EmailStepInput());
            } else if ("end".equalsIgnoreCase(mappingValue)) {
                result.setEndStepInput(new EndStepInput());
            } else if ("enroll".equalsIgnoreCase(mappingValue)) {
                result.setEnrollStepInput(new EnrollStepInput());
            } else if ("http".equalsIgnoreCase(mappingValue)) {
                result.setHttpStepInput(new HttpStepInput());
            } else if ("notify".equalsIgnoreCase(mappingValue)) {
                result.setNotifyStepInput(new NotifyStepInput());
            } else if ("record_opt_out".equalsIgnoreCase(mappingValue)) {
                result.setRecordOptOutStepInput(new RecordOptOutStepInput());
            } else if ("remove_tag".equalsIgnoreCase(mappingValue)) {
                result.setRemoveTagStepInput(new RemoveTagStepInput());
            } else if ("set_field".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldStepInput(new SetFieldStepInput());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setSmsStepInput(new SmsStepInput());
            } else if ("split".equalsIgnoreCase(mappingValue)) {
                result.setSplitStepInput(new SplitStepInput());
            } else if ("telegram".equalsIgnoreCase(mappingValue)) {
                result.setTelegramStepInput(new TelegramStepInput());
            } else if ("wait_for_event".equalsIgnoreCase(mappingValue)) {
                result.setWaitForEventStepInput(new WaitForEventStepInput());
            } else if ("wait".equalsIgnoreCase(mappingValue)) {
                result.setWaitStepInput(new WaitStepInput());
            } else if ("wait_until".equalsIgnoreCase(mappingValue)) {
                result.setWaitUntilStepInput(new WaitUntilStepInput());
            }
        }
        return result;
    }
    /**
     * Gets the ApplyTagStepInput property value. Composed type representation for type {@link ApplyTagStepInput}
     * @return a {@link ApplyTagStepInput}
     */
    @jakarta.annotation.Nullable
    public ApplyTagStepInput getApplyTagStepInput() {
        return this.backingStore.get("applyTagStepInput");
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
     * Gets the BranchStepInput property value. Composed type representation for type {@link BranchStepInput}
     * @return a {@link BranchStepInput}
     */
    @jakarta.annotation.Nullable
    public BranchStepInput getBranchStepInput() {
        return this.backingStore.get("branchStepInput");
    }
    /**
     * Gets the EmailStepInput property value. Composed type representation for type {@link EmailStepInput}
     * @return a {@link EmailStepInput}
     */
    @jakarta.annotation.Nullable
    public EmailStepInput getEmailStepInput() {
        return this.backingStore.get("emailStepInput");
    }
    /**
     * Gets the EndStepInput property value. Composed type representation for type {@link EndStepInput}
     * @return a {@link EndStepInput}
     */
    @jakarta.annotation.Nullable
    public EndStepInput getEndStepInput() {
        return this.backingStore.get("endStepInput");
    }
    /**
     * Gets the EnrollStepInput property value. Composed type representation for type {@link EnrollStepInput}
     * @return a {@link EnrollStepInput}
     */
    @jakarta.annotation.Nullable
    public EnrollStepInput getEnrollStepInput() {
        return this.backingStore.get("enrollStepInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getApplyTagStepInput() != null) {
            return this.getApplyTagStepInput().getFieldDeserializers();
        } else if (this.getBranchStepInput() != null) {
            return this.getBranchStepInput().getFieldDeserializers();
        } else if (this.getEmailStepInput() != null) {
            return this.getEmailStepInput().getFieldDeserializers();
        } else if (this.getEndStepInput() != null) {
            return this.getEndStepInput().getFieldDeserializers();
        } else if (this.getEnrollStepInput() != null) {
            return this.getEnrollStepInput().getFieldDeserializers();
        } else if (this.getHttpStepInput() != null) {
            return this.getHttpStepInput().getFieldDeserializers();
        } else if (this.getNotifyStepInput() != null) {
            return this.getNotifyStepInput().getFieldDeserializers();
        } else if (this.getRecordOptOutStepInput() != null) {
            return this.getRecordOptOutStepInput().getFieldDeserializers();
        } else if (this.getRemoveTagStepInput() != null) {
            return this.getRemoveTagStepInput().getFieldDeserializers();
        } else if (this.getSetFieldStepInput() != null) {
            return this.getSetFieldStepInput().getFieldDeserializers();
        } else if (this.getSmsStepInput() != null) {
            return this.getSmsStepInput().getFieldDeserializers();
        } else if (this.getSplitStepInput() != null) {
            return this.getSplitStepInput().getFieldDeserializers();
        } else if (this.getTelegramStepInput() != null) {
            return this.getTelegramStepInput().getFieldDeserializers();
        } else if (this.getWaitForEventStepInput() != null) {
            return this.getWaitForEventStepInput().getFieldDeserializers();
        } else if (this.getWaitStepInput() != null) {
            return this.getWaitStepInput().getFieldDeserializers();
        } else if (this.getWaitUntilStepInput() != null) {
            return this.getWaitUntilStepInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the HttpStepInput property value. Composed type representation for type {@link HttpStepInput}
     * @return a {@link HttpStepInput}
     */
    @jakarta.annotation.Nullable
    public HttpStepInput getHttpStepInput() {
        return this.backingStore.get("httpStepInput");
    }
    /**
     * Gets the NotifyStepInput property value. Composed type representation for type {@link NotifyStepInput}
     * @return a {@link NotifyStepInput}
     */
    @jakarta.annotation.Nullable
    public NotifyStepInput getNotifyStepInput() {
        return this.backingStore.get("notifyStepInput");
    }
    /**
     * Gets the RecordOptOutStepInput property value. Composed type representation for type {@link RecordOptOutStepInput}
     * @return a {@link RecordOptOutStepInput}
     */
    @jakarta.annotation.Nullable
    public RecordOptOutStepInput getRecordOptOutStepInput() {
        return this.backingStore.get("recordOptOutStepInput");
    }
    /**
     * Gets the RemoveTagStepInput property value. Composed type representation for type {@link RemoveTagStepInput}
     * @return a {@link RemoveTagStepInput}
     */
    @jakarta.annotation.Nullable
    public RemoveTagStepInput getRemoveTagStepInput() {
        return this.backingStore.get("removeTagStepInput");
    }
    /**
     * Gets the SetFieldStepInput property value. Composed type representation for type {@link SetFieldStepInput}
     * @return a {@link SetFieldStepInput}
     */
    @jakarta.annotation.Nullable
    public SetFieldStepInput getSetFieldStepInput() {
        return this.backingStore.get("setFieldStepInput");
    }
    /**
     * Gets the SmsStepInput property value. Composed type representation for type {@link SmsStepInput}
     * @return a {@link SmsStepInput}
     */
    @jakarta.annotation.Nullable
    public SmsStepInput getSmsStepInput() {
        return this.backingStore.get("smsStepInput");
    }
    /**
     * Gets the SplitStepInput property value. Composed type representation for type {@link SplitStepInput}
     * @return a {@link SplitStepInput}
     */
    @jakarta.annotation.Nullable
    public SplitStepInput getSplitStepInput() {
        return this.backingStore.get("splitStepInput");
    }
    /**
     * Gets the TelegramStepInput property value. Composed type representation for type {@link TelegramStepInput}
     * @return a {@link TelegramStepInput}
     */
    @jakarta.annotation.Nullable
    public TelegramStepInput getTelegramStepInput() {
        return this.backingStore.get("telegramStepInput");
    }
    /**
     * Gets the WaitForEventStepInput property value. Composed type representation for type {@link WaitForEventStepInput}
     * @return a {@link WaitForEventStepInput}
     */
    @jakarta.annotation.Nullable
    public WaitForEventStepInput getWaitForEventStepInput() {
        return this.backingStore.get("waitForEventStepInput");
    }
    /**
     * Gets the WaitStepInput property value. Composed type representation for type {@link WaitStepInput}
     * @return a {@link WaitStepInput}
     */
    @jakarta.annotation.Nullable
    public WaitStepInput getWaitStepInput() {
        return this.backingStore.get("waitStepInput");
    }
    /**
     * Gets the WaitUntilStepInput property value. Composed type representation for type {@link WaitUntilStepInput}
     * @return a {@link WaitUntilStepInput}
     */
    @jakarta.annotation.Nullable
    public WaitUntilStepInput getWaitUntilStepInput() {
        return this.backingStore.get("waitUntilStepInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getApplyTagStepInput() != null) {
            writer.writeObjectValue(null, this.getApplyTagStepInput());
        } else if (this.getBranchStepInput() != null) {
            writer.writeObjectValue(null, this.getBranchStepInput());
        } else if (this.getEmailStepInput() != null) {
            writer.writeObjectValue(null, this.getEmailStepInput());
        } else if (this.getEndStepInput() != null) {
            writer.writeObjectValue(null, this.getEndStepInput());
        } else if (this.getEnrollStepInput() != null) {
            writer.writeObjectValue(null, this.getEnrollStepInput());
        } else if (this.getHttpStepInput() != null) {
            writer.writeObjectValue(null, this.getHttpStepInput());
        } else if (this.getNotifyStepInput() != null) {
            writer.writeObjectValue(null, this.getNotifyStepInput());
        } else if (this.getRecordOptOutStepInput() != null) {
            writer.writeObjectValue(null, this.getRecordOptOutStepInput());
        } else if (this.getRemoveTagStepInput() != null) {
            writer.writeObjectValue(null, this.getRemoveTagStepInput());
        } else if (this.getSetFieldStepInput() != null) {
            writer.writeObjectValue(null, this.getSetFieldStepInput());
        } else if (this.getSmsStepInput() != null) {
            writer.writeObjectValue(null, this.getSmsStepInput());
        } else if (this.getSplitStepInput() != null) {
            writer.writeObjectValue(null, this.getSplitStepInput());
        } else if (this.getTelegramStepInput() != null) {
            writer.writeObjectValue(null, this.getTelegramStepInput());
        } else if (this.getWaitForEventStepInput() != null) {
            writer.writeObjectValue(null, this.getWaitForEventStepInput());
        } else if (this.getWaitStepInput() != null) {
            writer.writeObjectValue(null, this.getWaitStepInput());
        } else if (this.getWaitUntilStepInput() != null) {
            writer.writeObjectValue(null, this.getWaitUntilStepInput());
        }
    }
    /**
     * Sets the ApplyTagStepInput property value. Composed type representation for type {@link ApplyTagStepInput}
     * @param value Value to set for the ApplyTagStepInput property.
     */
    public void setApplyTagStepInput(@jakarta.annotation.Nullable final ApplyTagStepInput value) {
        this.backingStore.set("applyTagStepInput", value);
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
     * Sets the BranchStepInput property value. Composed type representation for type {@link BranchStepInput}
     * @param value Value to set for the BranchStepInput property.
     */
    public void setBranchStepInput(@jakarta.annotation.Nullable final BranchStepInput value) {
        this.backingStore.set("branchStepInput", value);
    }
    /**
     * Sets the EmailStepInput property value. Composed type representation for type {@link EmailStepInput}
     * @param value Value to set for the EmailStepInput property.
     */
    public void setEmailStepInput(@jakarta.annotation.Nullable final EmailStepInput value) {
        this.backingStore.set("emailStepInput", value);
    }
    /**
     * Sets the EndStepInput property value. Composed type representation for type {@link EndStepInput}
     * @param value Value to set for the EndStepInput property.
     */
    public void setEndStepInput(@jakarta.annotation.Nullable final EndStepInput value) {
        this.backingStore.set("endStepInput", value);
    }
    /**
     * Sets the EnrollStepInput property value. Composed type representation for type {@link EnrollStepInput}
     * @param value Value to set for the EnrollStepInput property.
     */
    public void setEnrollStepInput(@jakarta.annotation.Nullable final EnrollStepInput value) {
        this.backingStore.set("enrollStepInput", value);
    }
    /**
     * Sets the HttpStepInput property value. Composed type representation for type {@link HttpStepInput}
     * @param value Value to set for the HttpStepInput property.
     */
    public void setHttpStepInput(@jakarta.annotation.Nullable final HttpStepInput value) {
        this.backingStore.set("httpStepInput", value);
    }
    /**
     * Sets the NotifyStepInput property value. Composed type representation for type {@link NotifyStepInput}
     * @param value Value to set for the NotifyStepInput property.
     */
    public void setNotifyStepInput(@jakarta.annotation.Nullable final NotifyStepInput value) {
        this.backingStore.set("notifyStepInput", value);
    }
    /**
     * Sets the RecordOptOutStepInput property value. Composed type representation for type {@link RecordOptOutStepInput}
     * @param value Value to set for the RecordOptOutStepInput property.
     */
    public void setRecordOptOutStepInput(@jakarta.annotation.Nullable final RecordOptOutStepInput value) {
        this.backingStore.set("recordOptOutStepInput", value);
    }
    /**
     * Sets the RemoveTagStepInput property value. Composed type representation for type {@link RemoveTagStepInput}
     * @param value Value to set for the RemoveTagStepInput property.
     */
    public void setRemoveTagStepInput(@jakarta.annotation.Nullable final RemoveTagStepInput value) {
        this.backingStore.set("removeTagStepInput", value);
    }
    /**
     * Sets the SetFieldStepInput property value. Composed type representation for type {@link SetFieldStepInput}
     * @param value Value to set for the SetFieldStepInput property.
     */
    public void setSetFieldStepInput(@jakarta.annotation.Nullable final SetFieldStepInput value) {
        this.backingStore.set("setFieldStepInput", value);
    }
    /**
     * Sets the SmsStepInput property value. Composed type representation for type {@link SmsStepInput}
     * @param value Value to set for the SmsStepInput property.
     */
    public void setSmsStepInput(@jakarta.annotation.Nullable final SmsStepInput value) {
        this.backingStore.set("smsStepInput", value);
    }
    /**
     * Sets the SplitStepInput property value. Composed type representation for type {@link SplitStepInput}
     * @param value Value to set for the SplitStepInput property.
     */
    public void setSplitStepInput(@jakarta.annotation.Nullable final SplitStepInput value) {
        this.backingStore.set("splitStepInput", value);
    }
    /**
     * Sets the TelegramStepInput property value. Composed type representation for type {@link TelegramStepInput}
     * @param value Value to set for the TelegramStepInput property.
     */
    public void setTelegramStepInput(@jakarta.annotation.Nullable final TelegramStepInput value) {
        this.backingStore.set("telegramStepInput", value);
    }
    /**
     * Sets the WaitForEventStepInput property value. Composed type representation for type {@link WaitForEventStepInput}
     * @param value Value to set for the WaitForEventStepInput property.
     */
    public void setWaitForEventStepInput(@jakarta.annotation.Nullable final WaitForEventStepInput value) {
        this.backingStore.set("waitForEventStepInput", value);
    }
    /**
     * Sets the WaitStepInput property value. Composed type representation for type {@link WaitStepInput}
     * @param value Value to set for the WaitStepInput property.
     */
    public void setWaitStepInput(@jakarta.annotation.Nullable final WaitStepInput value) {
        this.backingStore.set("waitStepInput", value);
    }
    /**
     * Sets the WaitUntilStepInput property value. Composed type representation for type {@link WaitUntilStepInput}
     * @param value Value to set for the WaitUntilStepInput property.
     */
    public void setWaitUntilStepInput(@jakarta.annotation.Nullable final WaitUntilStepInput value) {
        this.backingStore.set("waitUntilStepInput", value);
    }
}
