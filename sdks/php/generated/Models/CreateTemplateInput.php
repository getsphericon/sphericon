<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Request body for creating a template
*/
class CreateTemplateInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateTemplateInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateTemplateInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateTemplateInput {
        return new CreateTemplateInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the doc property value. The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored.
     * @return array<EmailBlock>|null
    */
    public function getDoc(): ?array {
        $val = $this->getBackingStore()->get('doc');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EmailBlock::class);
            /** @var array<EmailBlock>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'doc'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'doc' => fn(ParseNode $n) => $o->setDoc($n->getCollectionOfObjectValues([EmailBlock::class, 'createFromDiscriminatorValue'])),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'previewText' => fn(ParseNode $n) => $o->setPreviewText($n->getStringValue()),
            'purpose' => fn(ParseNode $n) => $o->setPurpose($n->getEnumValue(TemplatePurpose::class)),
            'style' => fn(ParseNode $n) => $o->setStyle($n->getObjectValue([MessageStyleInput::class, 'createFromDiscriminatorValue'])),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getStringValue()),
        ];
    }

    /**
     * Gets the name property value. Template name
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the previewText property value. The line an inbox shows after the subject; empty for none
     * @return string|null
    */
    public function getPreviewText(): ?string {
        $val = $this->getBackingStore()->get('previewText');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previewText'");
    }

    /**
     * Gets the purpose property value. What the template is for; it cannot be changed afterwards
     * @return TemplatePurpose|null
    */
    public function getPurpose(): ?TemplatePurpose {
        $val = $this->getBackingStore()->get('purpose');
        if (is_null($val) || $val instanceof TemplatePurpose) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'purpose'");
    }

    /**
     * Gets the style property value. The message's style; without one the template takes the Workspace's Brand kit
     * @return MessageStyleInput|null
    */
    public function getStyle(): ?MessageStyleInput {
        $val = $this->getBackingStore()->get('style');
        if (is_null($val) || $val instanceof MessageStyleInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'style'");
    }

    /**
     * Gets the subject property value. Default subject line
     * @return string|null
    */
    public function getSubject(): ?string {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subject'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('doc', $this->getDoc());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeStringValue('previewText', $this->getPreviewText());
        $writer->writeEnumValue('purpose', $this->getPurpose());
        $writer->writeObjectValue('style', $this->getStyle());
        $writer->writeStringValue('subject', $this->getSubject());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the doc property value. The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored.
     * @param array<EmailBlock>|null $value Value to set for the doc property.
    */
    public function setDoc(?array $value): void {
        $this->getBackingStore()->set('doc', $value);
    }

    /**
     * Sets the name property value. Template name
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the previewText property value. The line an inbox shows after the subject; empty for none
     * @param string|null $value Value to set for the previewText property.
    */
    public function setPreviewText(?string $value): void {
        $this->getBackingStore()->set('previewText', $value);
    }

    /**
     * Sets the purpose property value. What the template is for; it cannot be changed afterwards
     * @param TemplatePurpose|null $value Value to set for the purpose property.
    */
    public function setPurpose(?TemplatePurpose $value): void {
        $this->getBackingStore()->set('purpose', $value);
    }

    /**
     * Sets the style property value. The message's style; without one the template takes the Workspace's Brand kit
     * @param MessageStyleInput|null $value Value to set for the style property.
    */
    public function setStyle(?MessageStyleInput $value): void {
        $this->getBackingStore()->set('style', $value);
    }

    /**
     * Sets the subject property value. Default subject line
     * @param string|null $value Value to set for the subject property.
    */
    public function setSubject(?string $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

}
