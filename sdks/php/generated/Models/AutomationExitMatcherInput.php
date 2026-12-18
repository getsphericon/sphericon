<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

class AutomationExitMatcherInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationExitMatcherInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationExitMatcherInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationExitMatcherInput {
        return new AutomationExitMatcherInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the coversAutomationEmail property value. For email.unsubscribed, require the source opted out of to cover this Automation'smarketing email. Use true to match this Automation, its Topic, or all marketing email.
     * @return bool|null
    */
    public function getCoversAutomationEmail(): ?bool {
        $val = $this->getBackingStore()->get('coversAutomationEmail');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'coversAutomationEmail'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'coversAutomationEmail' => fn(ParseNode $n) => $o->setCoversAutomationEmail($n->getBooleanValue()),
            'filter' => fn(ParseNode $n) => $o->setFilter($n->getObjectValue([EventFilterInput::class, 'createFromDiscriminatorValue'])),
            'selection' => fn(ParseNode $n) => $o->setSelection($n->getObjectValue([AutomationExitSelectionInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the filter property value. An Event matcher's filter (ADR 0133): the tests of the Event's own properties it holds. Aproperty the Event lacks, or holds with another type, fails its test, so a `not` over it holds.
     * @return EventFilterInput|null
    */
    public function getFilter(): ?EventFilterInput {
        $val = $this->getBackingStore()->get('filter');
        if (is_null($val) || $val instanceof EventFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filter'");
    }

    /**
     * Gets the selection property value. The selection property
     * @return AutomationExitSelectionInput|null
    */
    public function getSelection(): ?AutomationExitSelectionInput {
        $val = $this->getBackingStore()->get('selection');
        if (is_null($val) || $val instanceof AutomationExitSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'selection'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('coversAutomationEmail', $this->getCoversAutomationEmail());
        $writer->writeObjectValue('filter', $this->getFilter());
        $writer->writeObjectValue('selection', $this->getSelection());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the coversAutomationEmail property value. For email.unsubscribed, require the source opted out of to cover this Automation'smarketing email. Use true to match this Automation, its Topic, or all marketing email.
     * @param bool|null $value Value to set for the coversAutomationEmail property.
    */
    public function setCoversAutomationEmail(?bool $value): void {
        $this->getBackingStore()->set('coversAutomationEmail', $value);
    }

    /**
     * Sets the filter property value. An Event matcher's filter (ADR 0133): the tests of the Event's own properties it holds. Aproperty the Event lacks, or holds with another type, fails its test, so a `not` over it holds.
     * @param EventFilterInput|null $value Value to set for the filter property.
    */
    public function setFilter(?EventFilterInput $value): void {
        $this->getBackingStore()->set('filter', $value);
    }

    /**
     * Sets the selection property value. The selection property
     * @param AutomationExitSelectionInput|null $value Value to set for the selection property.
    */
    public function setSelection(?AutomationExitSelectionInput $value): void {
        $this->getBackingStore()->set('selection', $value);
    }

}
